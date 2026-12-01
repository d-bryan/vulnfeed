{{/*
Chart name, truncated to the 63 characters Kubernetes allows in a name.
*/}}
{{- define "vulnfeed.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Fully qualified name for the release's objects. Release "vulnfeed" gives
"vulnfeed".
*/}}
{{- define "vulnfeed.fullname" -}}
{{- if .Values.fullnameOverride }}
{{- .Values.fullnameOverride | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- $name := default .Chart.Name .Values.nameOverride }}
{{- if contains $name .Release.Name }}
{{- .Release.Name | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- printf "%s-%s" .Release.Name $name | trunc 63 | trimSuffix "-" }}
{{- end }}
{{- end }}
{{- end }}

{{/*
Selector labels. Takes (dict "ctx" $ "component" "serve").
*/}}
{{- define "vulnfeed.selectorLabels" -}}
app.kubernetes.io/name: {{ include "vulnfeed.name" .ctx }}
app.kubernetes.io/instance: {{ .ctx.Release.Name }}
app.kubernetes.io/component: {{ .component }}
{{- end }}

{{/*
Common labels. Takes (dict "ctx" $ "component" "serve").
*/}}
{{- define "vulnfeed.labels" -}}
helm.sh/chart: {{ printf "%s-%s" .ctx.Chart.Name .ctx.Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
{{ include "vulnfeed.selectorLabels" . }}
app.kubernetes.io/version: {{ .ctx.Chart.AppVersion | quote }}
app.kubernetes.io/managed-by: {{ .ctx.Release.Service }}
{{- end }}

{{/*
The Secret holding the three passwords: auth.existingSecret, or the one this
chart renders.
*/}}
{{- define "vulnfeed.secretName" -}}
{{- if .Values.auth.existingSecret }}
{{- .Values.auth.existingSecret }}
{{- else }}
{{- printf "%s-auth" (include "vulnfeed.fullname" .) }}
{{- end }}
{{- end }}

{{/*
One password from auth.<key>, checked. Takes (dict "ctx" $ "key" "servePassword").
Passwords end up in DSNs and shell environments upstream, so only letters,
digits, "-" and "_" are allowed. The chart never generates one: Tilt renders
with `helm template`, where lookup is empty, so a generated password would
change on every deploy.
*/}}
{{- define "vulnfeed.password" -}}
{{- $v := index .ctx.Values.auth .key }}
{{- if not $v }}
{{- fail (printf "auth.%s is required (or set auth.existingSecret)" .key) }}
{{- end }}
{{- if not (regexMatch "^[A-Za-z0-9_-]+$" $v) }}
{{- fail (printf "auth.%s must match ^[A-Za-z0-9_-]+$" .key) }}
{{- end }}
{{- $v }}
{{- end }}

{{/*
PostgreSQL host: the chart's own Service, or postgresql.host when the chart's
PostgreSQL is disabled.
*/}}
{{- define "vulnfeed.dbHost" -}}
{{- if .Values.postgresql.enabled }}
{{- printf "%s-postgresql" (include "vulnfeed.fullname" .) }}
{{- else }}
{{- required "postgresql.host is required when postgresql.enabled is false" .Values.postgresql.host }}
{{- end }}
{{- end }}

{{/*
libpq sslmode: postgresql.sslmode, or by default "disable" for the chart's own
PostgreSQL (in-cluster, no TLS) and "require" for an external host, so
passwords never cross the network in clear text by default.
*/}}
{{- define "vulnfeed.sslmode" -}}
{{- if .Values.postgresql.sslmode }}
{{- .Values.postgresql.sslmode }}
{{- else if .Values.postgresql.enabled }}
{{- "disable" }}
{{- else }}
{{- "require" }}
{{- end }}
{{- end }}

{{/*
A password-less DSN for one role. Takes (dict "ctx" $ "role" "vulnfeed_serve").
The password comes from PGPASSWORD, so it never needs URL-encoding.
*/}}
{{- define "vulnfeed.dsn" -}}
{{- $pg := .ctx.Values.postgresql }}
{{- printf "postgres://%s@%s:%v/%s?sslmode=%s" .role (include "vulnfeed.dbHost" .ctx) $pg.port $pg.database (include "vulnfeed.sslmode" .ctx) }}
{{- end }}

{{/*
Host names serve answers to: the Service's in-cluster names, then
serve.allowedHosts.
*/}}
{{- define "vulnfeed.allowedHosts" -}}
{{- $svc := include "vulnfeed.fullname" . }}
{{- $ns := .Release.Namespace }}
{{- $hosts := list $svc (printf "%s.%s" $svc $ns) (printf "%s.%s.svc" $svc $ns) (printf "%s.%s.svc.cluster.local" $svc $ns) }}
{{- concat $hosts .Values.serve.allowedHosts | join "," }}
{{- end }}
