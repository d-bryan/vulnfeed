{{/*
Chart name, truncated to the 63 characters Kubernetes allows in a name.
*/}}
{{- define "vulnfeed-client.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Fully qualified name. Release "vulnfeed-client" gives "vulnfeed-client".
*/}}
{{- define "vulnfeed-client.fullname" -}}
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

{{- define "vulnfeed-client.selectorLabels" -}}
app.kubernetes.io/name: {{ include "vulnfeed-client.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/component: web
{{- end }}

{{- define "vulnfeed-client.labels" -}}
helm.sh/chart: {{ printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
{{ include "vulnfeed-client.selectorLabels" . }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}

{{/*
The vulnfeed API nginx proxies /v1 to: server.url, or the server Service's
fully qualified in-cluster name. nginx's resolver ignores resolv.conf search
domains, so a short Service name would not resolve.
*/}}
{{- define "vulnfeed-client.upstream" -}}
{{- if .Values.server.url }}
{{- .Values.server.url }}
{{- else }}
{{- printf "http://%s.%s.svc.cluster.local:%v" .Values.server.serviceName .Release.Namespace .Values.server.port }}
{{- end }}
{{- end }}

{{/*
Host names nginx answers to: the loopback names, then serverNames. Any other
Host gets 421.
*/}}
{{- define "vulnfeed-client.serverNames" -}}
{{- concat (list "localhost" "127.0.0.1" "[::1]") .Values.serverNames | join " " }}
{{- end }}
