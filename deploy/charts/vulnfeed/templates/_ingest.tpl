{{/*
libpq connection env for the postgres-image helpers (pg_isready, psql).
Takes (dict "ctx" $) for host settings only, or adds "user" and
"passwordKey" (a key of the auth Secret) for a login. "probe" true leaves
PGSSLMODE at libpq's default: pg_isready reports a TLS mismatch as "no
response", which would turn a clear SSL error in the loads into a 10-minute
wait.

PGUSER is always set (postgres when there is no login; pg_isready never
authenticates). Without it libpq looks up the user name, and UID 65532 has
no passwd entry in the postgres image, so pg_isready answers "no attempt"
and never connects. (`podman run --user` adds a passwd entry; Kubernetes
doesn't.)
*/}}
{{- define "vulnfeed.pgEnv" -}}
- name: PGHOST
  value: {{ include "vulnfeed.dbHost" .ctx | quote }}
- name: PGPORT
  value: {{ .ctx.Values.postgresql.port | toString | quote }}
- name: PGDATABASE
  value: {{ .ctx.Values.postgresql.database | quote }}
{{- if not .probe }}
- name: PGSSLMODE
  value: {{ include "vulnfeed.sslmode" .ctx | quote }}
{{- end }}
- name: PGCONNECT_TIMEOUT
  value: "5"
- name: PGUSER
  value: {{ .user | default "postgres" | quote }}
{{- if .user }}
- name: PGPASSWORD
  valueFrom:
    secretKeyRef:
      name: {{ include "vulnfeed.secretName" .ctx }}
      key: {{ .passwordKey }}
{{- end }}
{{- end }}

{{/*
The first-load Job's name: <fullname>-ingest on install (revision 1, and
always under `helm template`), <fullname>-ingest-r<revision> after that.
*/}}
{{- define "vulnfeed.ingestJobName" -}}
{{- $base := printf "%s-ingest" (include "vulnfeed.fullname" .) }}
{{- if gt (int .Release.Revision) 1 }}
{{- printf "%s-r%d" $base (int .Release.Revision) | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- $base }}
{{- end }}
{{- end }}

{{/*
Where load pods run: ingest.nodeSelector and ingest.tolerations as given, and
ingest.affinity, which by default prefers a node without this release's serve
pod (a soft preference: on a one-node cluster the pod still schedules).
*/}}
{{- define "vulnfeed.ingestPlacement" -}}
{{- with .Values.ingest.nodeSelector }}
nodeSelector:
  {{- toYaml . | nindent 2 }}
{{- end }}
{{- with .Values.ingest.tolerations }}
tolerations:
  {{- toYaml . | nindent 2 }}
{{- end }}
affinity:
{{- if .Values.ingest.affinity }}
  {{- toYaml .Values.ingest.affinity | nindent 2 }}
{{- else }}
  podAntiAffinity:
    preferredDuringSchedulingIgnoredDuringExecution:
      - weight: 100
        podAffinityTerm:
          topologyKey: kubernetes.io/hostname
          labelSelector:
            matchLabels:
              {{- include "vulnfeed.selectorLabels" (dict "ctx" . "component" "serve") | nindent 14 }}
{{- end }}
{{- end }}

{{/*
Container securityContext for everything but PostgreSQL itself: UID 65532,
no privilege escalation, no capabilities. Takes (dict "readOnlyRootFilesystem" bool).
*/}}
{{- define "vulnfeed.restrictedSecurityContext" -}}
runAsNonRoot: true
runAsUser: 65532
runAsGroup: 65532
{{- if .readOnlyRootFilesystem }}
readOnlyRootFilesystem: true
{{- end }}
allowPrivilegeEscalation: false
capabilities:
  drop: [ALL]
seccompProfile:
  type: RuntimeDefault
{{- end }}

{{/*
Small requests for the postgres-image helper containers.
*/}}
{{- define "vulnfeed.helperResources" -}}
requests:
  cpu: 10m
  memory: 16Mi
limits:
  memory: 64Mi
{{- end }}

{{/*
Pod spec shared by the first-load Job and the refresh CronJob. Takes
(dict "ctx" $ "skipIfLoaded" bool).

  wait-for-postgresql  until PostgreSQL accepts TCP connections
  check-loaded         first load only: marks a database that has data, or
                       that another load is filling
  <ingest.jobs>        one load each, strictly in order, via ingest-run.sh
*/}}
{{- define "vulnfeed.ingestPod" -}}
{{- $ctx := .ctx }}
{{- $skip := .skipIfLoaded }}
{{- $dsn := include "vulnfeed.dsn" (dict "ctx" $ctx "role" "vulnfeed_ingest") -}}
restartPolicy: Never
{{- with $ctx.Values.imagePullSecrets }}
imagePullSecrets:
  {{- toYaml . | nindent 2 }}
{{- end }}
automountServiceAccountToken: false
enableServiceLinks: false
{{ include "vulnfeed.ingestPlacement" $ctx | trim }}
initContainers:
  # A load that starts before PostgreSQL is up exits 1, and the Job never
  # retries. pg_isready goes over TCP: initdb's temporary server is
  # socket-only.
  - name: wait-for-postgresql
    image: {{ $ctx.Values.postgresql.image | quote }}
    command:
      - /bin/sh
      - -c
      - |
        i=0
        until pg_isready --quiet; do
          i=$((i + 1))
          if [ "$i" -ge 120 ]; then
            echo "PostgreSQL at $PGHOST:$PGPORT is not accepting connections after 10 minutes" >&2
            exit 1
          fi
          sleep 5
        done
        echo "PostgreSQL at $PGHOST:$PGPORT is ready"
    env:
      {{- include "vulnfeed.pgEnv" (dict "ctx" $ctx "probe" true) | nindent 6 }}
    resources:
      {{- include "vulnfeed.helperResources" . | nindent 6 }}
    securityContext:
      {{- include "vulnfeed.restrictedSecurityContext" (dict "readOnlyRootFilesystem" true) | nindent 6 }}
  {{- if $skip }}
  # With data already in the database, leave a marker that makes every
  # load below skip.
  - name: check-loaded
    image: {{ $ctx.Values.postgresql.image | quote }}
    command: ["/bin/sh", "/opt/vulnfeed/data-state.sh", "check", "/run/vulnfeed/loaded"]
    env:
      {{- include "vulnfeed.pgEnv" (dict "ctx" $ctx "user" "vulnfeed_ingest" "passwordKey" "ingest-password") | nindent 6 }}
    resources:
      {{- include "vulnfeed.helperResources" . | nindent 6 }}
    securityContext:
      {{- include "vulnfeed.restrictedSecurityContext" (dict "readOnlyRootFilesystem" true) | nindent 6 }}
    volumeMounts:
      - name: config
        mountPath: /opt/vulnfeed/data-state.sh
        subPath: data-state.sh
        readOnly: true
      - name: state
        mountPath: /run/vulnfeed
  {{- end }}
  {{- range $ctx.Values.ingest.jobs }}
  - name: {{ .name }}
    image: {{ $ctx.Values.ingest.image | quote }}
    command: ["/bin/sh", "/opt/vulnfeed/ingest-run.sh"]
    args:
      {{- range .args }}
      - {{ . | toString | quote }}
      {{- end }}
    env:
      - name: VULNFEED_DATABASE_INGEST_DSN
        value: {{ $dsn | quote }}
      - name: PGPASSWORD
        valueFrom:
          secretKeyRef:
            name: {{ include "vulnfeed.secretName" $ctx }}
            key: ingest-password
      # Upstream's MITRE fetcher unpacks under the user cache dir; the image
      # sets this too, and the home directory doesn't exist.
      - name: XDG_CACHE_HOME
        value: /tmp/cache
      - name: GOMEMLIMIT
        value: {{ $ctx.Values.ingest.gomemlimit | quote }}
    resources:
      {{- toYaml $ctx.Values.ingest.resources | nindent 6 }}
    securityContext:
      {{- include "vulnfeed.restrictedSecurityContext" (dict "readOnlyRootFilesystem" false) | nindent 6 }}
    volumeMounts:
      - name: config
        mountPath: /etc/vulnfeed/config.yaml
        subPath: config.yaml
        readOnly: true
      - name: config
        mountPath: /opt/vulnfeed/ingest-run.sh
        subPath: ingest-run.sh
        readOnly: true
      - name: tmp
        mountPath: /tmp
      {{- if $skip }}
      - name: state
        mountPath: /run/vulnfeed
      {{- end }}
  {{- end }}
containers:
  - name: done
    image: {{ $ctx.Values.ingest.image | quote }}
    command: ["/bin/sh", "-c", "echo ingest complete"]
    resources:
      requests:
        cpu: 10m
        memory: 16Mi
      limits:
        memory: 32Mi
    securityContext:
      {{- include "vulnfeed.restrictedSecurityContext" (dict "readOnlyRootFilesystem" true) | nindent 6 }}
volumes:
  - name: config
    configMap:
      name: {{ include "vulnfeed.fullname" $ctx }}-config
  - name: tmp
    emptyDir:
      sizeLimit: {{ $ctx.Values.ingest.tmpSizeLimit | quote }}
  {{- if $skip }}
  - name: state
    emptyDir: {}
  {{- end }}
{{- end }}
