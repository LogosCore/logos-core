{{/*
Expand the chart name.
*/}}
{{- define "logos.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{/*
Fully qualified app name. Combines release + chart name unless overridden.
*/}}
{{- define "logos.fullname" -}}
{{- if .Values.fullnameOverride -}}
{{- .Values.fullnameOverride | trunc 63 | trimSuffix "-" -}}
{{- else -}}
{{- $name := default .Chart.Name .Values.nameOverride -}}
{{- if contains $name .Release.Name -}}
{{- .Release.Name | trunc 63 | trimSuffix "-" -}}
{{- else -}}
{{- printf "%s-%s" .Release.Name $name | trunc 63 | trimSuffix "-" -}}
{{- end -}}
{{- end -}}
{{- end -}}

{{/*
Component-scoped names. Used as Service / Deployment names so each pod
group is independently addressable.
*/}}
{{- define "logos.core.fullname" -}}
{{- printf "%s-core" (include "logos.fullname" .) | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{- define "logos.frontend.fullname" -}}
{{- printf "%s-frontend" (include "logos.fullname" .) | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{- define "logos.hocuspocus.fullname" -}}
{{- printf "%s-hocuspocus" (include "logos.fullname" .) | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{- define "logos.guacd.fullname" -}}
{{- printf "%s-guacd" (include "logos.fullname" .) | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{/*
Common chart labels — applied to every resource the chart owns.
*/}}
{{- define "logos.labels" -}}
helm.sh/chart: {{ printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
app.kubernetes.io/name: {{ include "logos.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
app.kubernetes.io/part-of: logos
{{- end -}}

{{/*
Per-component selector labels. Stable across upgrades — never include
chart version or other rolling values here.
*/}}
{{- define "logos.core.selectorLabels" -}}
app.kubernetes.io/name: {{ include "logos.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/component: core
{{- end -}}

{{- define "logos.frontend.selectorLabels" -}}
app.kubernetes.io/name: {{ include "logos.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/component: frontend
{{- end -}}

{{- define "logos.hocuspocus.selectorLabels" -}}
app.kubernetes.io/name: {{ include "logos.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/component: hocuspocus
{{- end -}}

{{- define "logos.guacenc.fullname" -}}
{{- printf "%s-guacenc" (include "logos.fullname" .) | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{- define "logos.guacenc.selectorLabels" -}}
app.kubernetes.io/name: {{ include "logos.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/component: guacenc
{{- end -}}

{{- define "logos.guacd.selectorLabels" -}}
app.kubernetes.io/name: {{ include "logos.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/component: guacd
{{- end -}}

{{/*
Resolve the image reference, applying global.imageRegistry if set so
operators mirroring images to a private registry only override one value.
*/}}
{{- define "logos.image" -}}
{{- $img := .image -}}
{{- $tag := default .root.Chart.AppVersion $img.tag -}}
{{- $registry := .root.Values.global.imageRegistry -}}
{{- if $registry -}}
{{- $repo := $img.repository | trimPrefix "ghcr.io/" | trimPrefix "docker.io/" -}}
{{- printf "%s/%s:%s" $registry $repo $tag -}}
{{- else -}}
{{- printf "%s:%s" $img.repository $tag -}}
{{- end -}}
{{- end -}}

{{/*
Name of the application Secret. When secrets.existingSecret is set we
defer to that name; otherwise we render and own the Secret ourselves.

The "owned" name uses a fixed `<release>-logos-secrets` shape so the
bitnami subcharts can reproduce it in their `auth.existingSecret`
field via `tpl` (subchart helpers cannot reach into logos.fullname).
*/}}
{{- define "logos.appSecretName" -}}
{{- if .Values.secrets.existingSecret -}}
{{- .Values.secrets.existingSecret -}}
{{- else -}}
{{- printf "%s-logos-secrets" .Release.Name | trunc 63 | trimSuffix "-" -}}
{{- end -}}
{{- end -}}

{{/*
ConfigMap name (non-secret env).
*/}}
{{- define "logos.configName" -}}
{{- printf "%s-config" (include "logos.fullname" .) -}}
{{- end -}}

{{/*
Image-pull secret list — merged from global.imagePullSecrets.
*/}}
{{- define "logos.imagePullSecrets" -}}
{{- with .Values.global.imagePullSecrets -}}
imagePullSecrets:
{{ toYaml . | indent 2 }}
{{- end -}}
{{- end -}}

{{/*
Hostnames for backend services. When the matching subchart is enabled
we point at its in-cluster Service; otherwise we trust external.* values.
*/}}
{{- define "logos.mongo.host" -}}
{{- if .Values.mongodb.enabled -}}
{{- printf "%s-mongodb" .Release.Name -}}
{{- else -}}
{{- required "external.mongodb.host is required when mongodb.enabled=false" .Values.external.mongodb.host -}}
{{- end -}}
{{- end -}}

{{- define "logos.mongo.port" -}}
{{- if .Values.mongodb.enabled -}}27017{{- else -}}{{ .Values.external.mongodb.port | default 27017 }}{{- end -}}
{{- end -}}

{{- define "logos.redis.host" -}}
{{- if .Values.redis.enabled -}}
{{- printf "%s-redis-master" .Release.Name -}}
{{- else -}}
{{- required "external.redis.host is required when redis.enabled=false" .Values.external.redis.host -}}
{{- end -}}
{{- end -}}

{{- define "logos.redis.port" -}}
{{- if .Values.redis.enabled -}}6379{{- else -}}{{ .Values.external.redis.port | default 6379 }}{{- end -}}
{{- end -}}

{{/*
RabbitMQ: core's control plane (module registration, management RPCs, live
logs) and the bus factories and channels join. The bundled chart's Service
is <release>-rabbitmq; its user is rabbitmq.auth.username, with the
password from the app Secret.
*/}}
{{- define "logos.rabbitmq.host" -}}
{{- if .Values.rabbitmq.enabled -}}
{{- printf "%s-rabbitmq" .Release.Name -}}
{{- else -}}
{{- required "external.rabbitmq.host is required when rabbitmq.enabled=false" .Values.external.rabbitmq.host -}}
{{- end -}}
{{- end -}}

{{- define "logos.rabbitmq.port" -}}
{{- if .Values.rabbitmq.enabled -}}5672{{- else -}}{{ .Values.external.rabbitmq.port | default 5672 }}{{- end -}}
{{- end -}}

{{- define "logos.rabbitmq.username" -}}
{{- if .Values.rabbitmq.enabled -}}{{ .Values.rabbitmq.auth.username }}{{- else -}}{{ required "external.rabbitmq.username is required when rabbitmq.enabled=false" .Values.external.rabbitmq.username }}{{- end -}}
{{- end -}}

{{- define "logos.rabbitmq.vhost" -}}
{{- if .Values.rabbitmq.enabled -}}/{{- else -}}{{ .Values.external.rabbitmq.vhost | default "/" }}{{- end -}}
{{- end -}}

{{- define "logos.rabbitmq.managementUrl" -}}
{{- if .Values.rabbitmq.enabled -}}
{{- printf "http://%s-rabbitmq:15672" .Release.Name -}}
{{- else -}}
{{- .Values.external.rabbitmq.managementUrl | default "" -}}
{{- end -}}
{{- end -}}

{{/*
SeaweedFS S3 endpoint URL. The bundled chart hardcodes the Service name
to `seaweedfs-s3` (NOT release-prefixed) — see
charts/seaweedfs/templates/s3-service.yaml. As a side-effect, two
logos releases cannot share a namespace when both bundle SeaweedFS;
deploy each release into its own namespace, or set seaweedfs.enabled=false
on all but one release and point the others at the shared external
endpoint.
*/}}
{{- define "logos.seaweedfs.s3Endpoint" -}}
{{- if .Values.seaweedfs.enabled -}}
{{- printf "http://seaweedfs-s3.%s.svc.cluster.local:8333" .Release.Namespace -}}
{{- else -}}
{{- required "external.seaweedfs.s3Endpoint is required when seaweedfs.enabled=false" .Values.external.seaweedfs.s3Endpoint -}}
{{- end -}}
{{- end -}}

{{/*
SeaweedFS's master, for the Storage page: the bundled chart's Service is
`seaweedfs-master` (not release-prefixed, as `seaweedfs-s3`), on the
master's port. With an external SeaweedFS, external.seaweedfs.masterUrl, or
none: the page shows what core's records say alone.
*/}}
{{- define "logos.seaweedfs.masterUrl" -}}
{{- if .Values.seaweedfs.enabled -}}
{{- printf "http://seaweedfs-master.%s.svc.cluster.local:%d" .Release.Namespace (int (dig "master" "port" 9333 .Values.seaweedfs)) -}}
{{- else -}}
{{- .Values.external.seaweedfs.masterUrl | default "" -}}
{{- end -}}
{{- end -}}

{{/*
SeaweedFS's master's gRPC address, a reclaim's (it compacts volumes one at a
time through it): the bundled chart's Service, on the master's grpcPort; with
an external SeaweedFS, external.seaweedfs.masterGrpc, or empty (core then
takes the master URL's host, its port plus 10000).
*/}}
{{- define "logos.seaweedfs.masterGrpc" -}}
{{- if .Values.seaweedfs.enabled -}}
{{- printf "seaweedfs-master.%s.svc.cluster.local:%d" .Release.Namespace (int (dig "master" "grpcPort" 19333 .Values.seaweedfs)) -}}
{{- else -}}
{{- .Values.external.seaweedfs.masterGrpc | default "" -}}
{{- end -}}
{{- end -}}

{{/*
In-cluster Service hostname for the hocuspocus internal HTTP API.
Used by core to call the disconnect / markdown-to-yjs endpoints.
*/}}
{{- define "logos.hocuspocus.internalUrl" -}}
{{- printf "http://%s:%d" (include "logos.hocuspocus.fullname" .) (int .Values.hocuspocus.httpPort) -}}
{{- end -}}

{{/*
URL hocuspocus posts onConnect/onDisconnect webhooks back to.
*/}}
{{- define "logos.core.webhookUrl" -}}
{{- printf "http://%s:%d/api/v1/internal/wiki/webhook" (include "logos.core.fullname" .) (int .Values.core.service.port) -}}
{{- end -}}
