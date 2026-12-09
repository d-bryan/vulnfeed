#!/usr/bin/env bash
set -euo pipefail

PROJECT_BASE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
DATA_DIR="${1:-data}"
OUT_DIR="${2:-schemas}"

DATA_DIR="${DATA_DIR%/}"
OUT_DIR="${OUT_DIR%/}"

if [[ ! -d "$DATA_DIR" ]]; then
  echo "Error: Directory '$DATA_DIR' does not exist." >&2
  exit 1
fi

TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

RECORDS_FILE="$TMP_DIR/records.tsv"
: > "$RECORDS_FILE"

sanitize_mermaid_type() {
  local raw_type="$1"
  local cleaned
  cleaned="$(printf '%s' "$raw_type" | sed -E 's/\([^)]*\)//g; s/^[[:space:]]+|[[:space:]]+$//g; s/[[:space:]]+/_/g')"
  if [[ -z "$cleaned" ]]; then
    printf 'any'
  else
    printf '%s' "$cleaned"
  fi
}

generate_mermaid_er() {
  local db_path="$1"
  local mmd_out="$2"
  local tables_file="$TMP_DIR/tables.txt"
  local rels_file="$TMP_DIR/rels.txt"

  : > "$mmd_out"
  : > "$rels_file"

  sqlite3 -readonly "$db_path" \
    "SELECT name FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%' ORDER BY name;" \
    > "$tables_file"

  echo "erDiagram" >> "$mmd_out"

  while IFS= read -r tbl; do
    [[ -z "$tbl" ]] && continue
    local escaped_tbl="${tbl//\'/\'\'}"

    local fk_cols="|"
    while IFS='|' read -r ref_tbl from_col _to_col; do
      [[ -z "$from_col" ]] && continue
      fk_cols="${fk_cols}${from_col}|"
    done < <(sqlite3 -readonly "$db_path" \
      "SELECT \"table\", \"from\", \"to\" FROM pragma_foreign_key_list('$escaped_tbl') ORDER BY id, seq;")

    local uk_cols="|"
    while IFS= read -r uk_col; do
      [[ -z "$uk_col" ]] && continue
      uk_cols="${uk_cols}${uk_col}|"
    done < <(sqlite3 -readonly "$db_path" \
      "SELECT MIN(ii.name) FROM pragma_index_list('$escaped_tbl') il JOIN pragma_index_info(il.name) ii WHERE il.\"unique\" = 1 AND il.origin IN ('u', 'c') GROUP BY il.name HAVING COUNT(*) = 1;")

    echo "    $tbl {" >> "$mmd_out"

    local notnull_cols="|"
    while IFS='|' read -r col_name col_type notnull pk; do
      [[ -z "$col_name" ]] && continue
      local m_type
      m_type="$(sanitize_mermaid_type "$col_type")"

      local key_tags=()
      [[ "$pk" -gt 0 ]] && key_tags+=("PK")
      [[ "$fk_cols" == *"|$col_name|"* ]] && key_tags+=("FK")
      [[ "$uk_cols" == *"|$col_name|"* ]] && key_tags+=("UK")

      local key_str=""
      if [[ ${#key_tags[@]} -gt 0 ]]; then
        local IFS=','
        key_str=" ${key_tags[*]}"
      fi

      local comment_str=""
      if [[ "$notnull" -eq 1 ]]; then
        notnull_cols="${notnull_cols}${col_name}|"
        comment_str=' "NOT NULL"'
      fi

      echo "        ${m_type} ${col_name}${key_str}${comment_str}" >> "$mmd_out"
    done < <(sqlite3 -readonly "$db_path" \
      "SELECT name, type, \"notnull\", pk FROM pragma_table_info('$escaped_tbl') ORDER BY cid;")

    echo "    }" >> "$mmd_out"

    while IFS='|' read -r ref_tbl from_col _to_col; do
      [[ -z "$ref_tbl" || -z "$from_col" ]] && continue
      local cardinality="|o--o{"
      if [[ "$notnull_cols" == *"|$from_col|"* ]]; then
        cardinality="||--o{"
      fi
      echo "    ${ref_tbl} ${cardinality} ${tbl} : \"${from_col}\"" >> "$rels_file"
    done < <(sqlite3 -readonly "$db_path" \
      "SELECT \"table\", \"from\", \"to\" FROM pragma_foreign_key_list('$escaped_tbl') ORDER BY id, seq;")
  done < "$tables_file"

  if [[ -s "$rels_file" ]]; then
    echo "" >> "$mmd_out"
    sort -u "$rels_file" >> "$mmd_out"
  fi
}

# Pass 1: Resolve CURRENT pointers, extract normalized DDL, and record SHA256 hashes
find "$DATA_DIR" \( -type f -o -type l \) -name "CURRENT" | sort | while IFS= read -r current_file; do
  source_dir="$(dirname "$current_file")"
  rel_path="${source_dir#"$DATA_DIR"/}"

  if [[ -L "$current_file" ]]; then
    db_path="$current_file"
  else
    db_name="$(tr -d '[:space:]' < "$current_file")"
    db_path="$source_dir/$db_name"
  fi

  if [[ ! -f "$db_path" ]]; then
    echo "Warning: Target database '$db_path' not found, skipping." >&2
    continue
  fi

  raw_sql="$TMP_DIR/raw/${rel_path}.sql"
  mkdir -p "$(dirname "$raw_sql")"
  sqlite3 -readonly "$db_path" ".schema --nosys --indent" > "$raw_sql"

  schema_hash="$(shasum -a 256 "$raw_sql" | awk '{print $1}')"
  printf '%s\t%s\t%s\n' "$schema_hash" "$rel_path" "$db_path" >> "$RECORDS_FILE"
done

# Pass 2: Deduplicate schemas into unique templates and generate Mermaid ER diagrams
TEMPLATES_DIR="$OUT_DIR/templates"
MANIFEST_FILE="$OUT_DIR/manifest.tsv"
mkdir -p "$TEMPLATES_DIR"
printf 'source\tsha256\ttemplate\n' > "$MANIFEST_FILE"

cut -f1 "$RECORDS_FILE" | sort -u | while IFS= read -r hash; do
  [[ -z "$hash" ]] && continue
  short_hash="${hash:0:8}"

  matches_file="$TMP_DIR/matches_${short_hash}.tsv"
  awk -F'\t' -v h="$hash" '$1 == h { print $0 }' "$RECORDS_FILE" > "$matches_file"

  match_count="$(wc -l < "$matches_file" | tr -d '[:space:]')"
  first_rel="$(head -n 1 "$matches_file" | cut -f2)"
  first_db="$(head -n 1 "$matches_file" | cut -f3)"
  top_group_count="$(cut -f2 "$matches_file" | cut -d'/' -f1 | sort -u | wc -l | tr -d '[:space:]')"
  top_group="$(printf '%s' "$first_rel" | cut -d'/' -f1)"

  if [[ "$match_count" -eq 1 ]]; then
    slug="${first_rel//\//_}"
    template_name="${slug}_${short_hash}"
  elif [[ "$top_group_count" -eq 1 ]]; then
    template_name="${top_group}_shared_${short_hash}"
  else
    template_name="shared_${short_hash}"
  fi

  tpl_sql="$TEMPLATES_DIR/${template_name}.sql"
  tpl_mmd="$TEMPLATES_DIR/${template_name}.mmd"

  {
    echo "-- Schema SHA256: $hash"
    echo "-- Matching sources ($match_count):"
    cut -f2 "$matches_file" | sed 's/^/--   /'
    echo ""
    cat "$TMP_DIR/raw/${first_rel}.sql"
  } > "$tpl_sql"

  generate_mermaid_er "$first_db" "$tpl_mmd"

  while IFS=$'\t' read -r _h rel_src _db; do
    printf '%s\t%s\t%s\n' "$rel_src" "$hash" "$template_name" >> "$MANIFEST_FILE"
  done < "$matches_file"

  echo "Generated $template_name ($match_count source(s))"
done

sort -o "$MANIFEST_FILE" "$MANIFEST_FILE"