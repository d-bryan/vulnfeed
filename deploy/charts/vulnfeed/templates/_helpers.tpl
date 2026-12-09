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
The data image serve mounts as its storage.dir. Required: serve without data
would answer every query with nothing. A missing data block (--set data=null)
or a blank value gets the same message.
*/}}
{{- define "vulnfeed.dataImage" -}}
{{- $image := get (.Values.data | default dict) "image" | default "" | toString | trim }}
{{- required "data.image is required: the data image serve mounts as its storage.dir" $image }}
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
