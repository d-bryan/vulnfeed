# -*- mode: Python -*-
# The local vulnfeed stack on kind: builds the three images from the sibling
# checkouts, deploys both charts with values/dev/, port-forwards the API and
# the client to loopback, and runs smoke checks once the first load is done.
#
#   make up     tilt up (creates the kind cluster first)
#   make e2e    tilt ci: the same, non-interactive, exits 0 when it's healthy
#   make down   tilt down, then deletes the cluster
#
# Options (after --): --ingest-all  load every source, not the small dev set
# (values/dev/ingest-all.yaml; needs 5-8 GiB of memory for the ingest pod).
#
# On Podman, Tilt needs DOCKER_HOST (the machine's API socket) and
# DOCKER_BUILDKIT=0; the make targets set both. See README.

CONTEXT = 'kind-vulnfeed'

# Only ever the local kind cluster. Checked by name, so a work cluster that
# Tilt would otherwise also refuse gets a clear message here.
if k8s_context() != CONTEXT:
    fail('refusing to deploy: the kube context is "%s", and this Tiltfile only deploys to "%s". Use make up / make e2e, or pass --context %s.' % (k8s_context(), CONTEXT, CONTEXT))
allow_k8s_contexts(CONTEXT)

config.define_bool('ingest-all')
cfg = config.parse()

# Sibling checkouts: found from git's common dir, so the same paths work from
# the main checkout and from a worktree under .claude/worktrees/.
def vf_root():
    root = os.getenv('VF_ROOT', '')
    if root:
        return root
    common = str(local('git rev-parse --path-format=absolute --git-common-dir', quiet=True, echo_off=True)).strip()
    return os.path.dirname(os.path.dirname(common))

ROOT = vf_root()

def checkout(name, var, marker):
    path = os.getenv(var, os.path.join(ROOT, name))
    if not os.path.exists(os.path.join(path, marker)):
        fail('%s checkout not found at %s (set %s)' % (name, path, var))
    return path

VULNFEED_SRC = checkout('vulnfeed', 'VULNFEED_SRC', 'Dockerfile')
CLIENT_SRC = checkout('vulnfeed-client', 'CLIENT_SRC', 'Dockerfile')
SDK_SRC = checkout('vulnfeed-sdk', 'SDK_SRC', 'examples/go/kb-superseded')

# Podman's Docker API has no build-cache prune endpoint.
docker_prune_settings(disable=True)

# Built through Podman's Docker API, then loaded into the kind node with
# `kind load`. Tilt swaps these names in the rendered manifests (values/dev/
# names them localhost/<name>:dev).
docker_build('localhost/vulnfeed', VULNFEED_SRC, target='serve')
docker_build('localhost/vulnfeed-ingest', VULNFEED_SRC, target='ingest')
docker_build('localhost/vulnfeed-client', CLIENT_SRC)

server_values = ['values/dev/vulnfeed.yaml']
if cfg.get('ingest-all', False):
    server_values.append('values/dev/ingest-all.yaml')

k8s_yaml(helm('charts/vulnfeed', name='vulnfeed', namespace='default', values=server_values))
k8s_yaml(helm('charts/vulnfeed-client', name='vulnfeed-client', namespace='default', values=['values/dev/vulnfeed-client.yaml']))

# PostgreSQL carries the objects serve and ingest need, so they exist before
# either starts.
k8s_resource(
    'vulnfeed-postgresql',
    objects=['vulnfeed-auth:secret', 'vulnfeed-config:configmap', 'vulnfeed-initdb:configmap',
             'vulnfeed-postgresql-data:persistentvolumeclaim'],
    labels=['server'],
)
# serve doesn't wait for data: it is ready once PostgreSQL answers.
k8s_resource(
    'vulnfeed',
    port_forwards=[port_forward(18080, 8080, name='API')],
    resource_deps=['vulnfeed-postgresql'],
    labels=['server'],
)
# The first load. It skips a database that already has data. Jobs are
# immutable: when the Job's spec changes, Tilt's apply fails and Tilt deletes
# and re-creates it on its own; an unchanged Job isn't run again.
k8s_resource('vulnfeed-ingest', resource_deps=['vulnfeed-postgresql'], labels=['data'])
# The refresh CronJob (Tilt treats a CronJob as a workload of its own).
k8s_resource('vulnfeed-ingest-refresh', resource_deps=['vulnfeed-postgresql'], labels=['data'])
# Run the refresh now instead of waiting for its schedule (a button in the
# Tilt UI). A refresh always loads.
local_resource(
    'vulnfeed-ingest-refresh-now',
    cmd='kubectl --context %s create job --from=cronjob/vulnfeed-ingest-refresh vulnfeed-ingest-refresh-manual-$(date +%%s)' % CONTEXT,
    auto_init=False,
    trigger_mode=TRIGGER_MODE_MANUAL,
    resource_deps=['vulnfeed-ingest-refresh'],
    labels=['data'],
)

k8s_resource(
    'vulnfeed-client',
    port_forwards=[port_forward(3000, 8080, name='client')],
    resource_deps=['vulnfeed'],
    labels=['client'],
)

# Once the first load is done and the client is up.
local_resource(
    'smoke',
    cmd='scripts/smoke.sh',
    env={'VULNFEED_SRC': VULNFEED_SRC, 'SDK_SRC': SDK_SRC},
    resource_deps=['vulnfeed-ingest', 'vulnfeed-client'],
    labels=['checks'],
)
