# -*- mode: Python -*-
# The local vulnfeed stack on kind: the vulnfeed chart (serve reading the
# data image) and the client built from web/, both with deploy/values/dev/
# (local images, not the charts' published defaults), the API and the client
# port-forwarded to loopback, and smoke checks once both are up.
#
# This file is at the repository root, so the paths below are relative to it:
# the charts, values and scripts are under deploy/. Run it through the deploy
# Makefile (make -C deploy up works from anywhere), or with tilt from the root.
#
#   make -C deploy up     tilt up (creates the kind cluster first)
#   make -C deploy e2e    tilt ci: the same, non-interactive, exits 0 when it's healthy
#   make -C deploy down   tilt down, then deletes the cluster
#
# serve and its data come from the local images localhost/vulnfeed:<tag> and
# localhost/vulnfeed-data:<tag> (built in server/), which the
# vulnfeed-images step loads into the kind node. Tilt doesn't build the data
# image: its 12 GB of inputs live in server/'s git-ignored directory, and
# a docker_build would rebuild and reload it whenever they changed.
#
# Options (after --): --from-source  build serve from server/
# instead of loading localhost/vulnfeed:<tag> (the data image is still loaded).
# Env: VULNFEED_IMAGE_TAG  the tag of both images (default 0.1.3); REPO_ROOT,
# VULNFEED_SRC, CLIENT_SRC, SDK_SRC  where the repository and its components are.
# REPO_ROOT moves them all; the client image always builds with ROOT as its
# context, so CLIENT_SRC only picks the directory of the Dockerfile (and its
# .dockerignore), not the client's source.
#
# On Podman, Tilt needs DOCKER_HOST (the machine's API socket) and
# DOCKER_BUILDKIT=0; the make targets set both. See deploy/README.md.

CONTEXT = 'kind-vulnfeed'
CLUSTER = 'vulnfeed'

# Only ever the local kind cluster. Checked by name, so a work cluster that
# Tilt would otherwise also refuse gets a clear message here.
if k8s_context() != CONTEXT:
    fail('refusing to deploy: the kube context is "%s", and this Tiltfile only deploys to "%s". Use make -C deploy up / make -C deploy e2e, or pass --context %s.' % (k8s_context(), CONTEXT, CONTEXT))
allow_k8s_contexts(CONTEXT)

config.define_bool('from-source')
cfg = config.parse()
FROM_SOURCE = cfg.get('from-source', False)

TAG = os.getenv('VULNFEED_IMAGE_TAG', '0.1.3')
SERVE_IMAGE = 'localhost/vulnfeed:%s' % TAG
DATA_IMAGE = 'localhost/vulnfeed-data:%s' % TAG

# The components are directories of this repository: server/, web/ and sdk/
# next to deploy/. The root is git's top level (each worktree is a full tree
# with its own), or REPO_ROOT when set. This file is at the root, so the two
# are the same unless REPO_ROOT names another tree.
ROOT = os.getenv('REPO_ROOT', '') or str(local('git rev-parse --show-toplevel', quiet=True, echo_off=True)).strip()

def checkout(name, var, marker):
    path = os.getenv(var, os.path.join(ROOT, name))
    if not os.path.exists(os.path.join(path, marker)):
        fail('%s checkout not found at %s (set %s)' % (name, path, var))
    return path

# server: --from-source builds serve from it, and smoke runs its
# examples/check-sources.sh.
VULNFEED_SRC = checkout('server', 'VULNFEED_SRC', 'Dockerfile')
CLIENT_SRC = checkout('web', 'CLIENT_SRC', 'Dockerfile')
SDK_SRC = checkout('sdk', 'SDK_SRC', 'examples/go/kb-superseded')

# Podman's Docker API has no build-cache prune endpoint.
docker_prune_settings(disable=True)

# Built through Podman's Docker API, then loaded into the kind node with
# `kind load`. Tilt swaps its own build tag in for every container image of
# the same repository (localhost/vulnfeed:<tag> for serve); it leaves the
# image volume's reference alone, so the data image is always the loaded one.
if FROM_SOURCE:
    docker_build('localhost/vulnfeed', VULNFEED_SRC, target='serve')
# The client builds from the repository root: its Dockerfile copies the
# workspace files and the SDK package, so the context is ROOT whatever
# CLIENT_SRC says; CLIENT_SRC only locates the Dockerfile. Tilt reads
# web/Dockerfile.dockerignore, the build context's allow-list, next to it (as
# Podman does).
docker_build('localhost/vulnfeed-client', ROOT, dockerfile=os.path.join(CLIENT_SRC, 'Dockerfile'))

k8s_yaml(helm(
    'deploy/charts/vulnfeed',
    name='vulnfeed',
    namespace='default',
    values=['deploy/values/dev/vulnfeed.yaml'],
    set=['serve.image=%s' % SERVE_IMAGE, 'data.image=%s' % DATA_IMAGE],
))
k8s_yaml(helm('deploy/charts/vulnfeed-client', name='vulnfeed-client', namespace='default', values=['deploy/values/dev/vulnfeed-client.yaml']))

# Loads the images serve needs into the node, skipping any the node already
# has with the same image ID. A rebuild under the same tag changes nothing in
# the Deployment, so after a load the script restarts serve itself (when it
# is already deployed). Re-run it from the Tilt UI after rebuilding an image.
LOADED = [DATA_IMAGE] if FROM_SOURCE else [SERVE_IMAGE, DATA_IMAGE]
local_resource(
    'vulnfeed-images',
    # A list runs the script directly: no shell to re-split VULNFEED_IMAGE_TAG.
    cmd=['deploy/scripts/load-images.sh', CLUSTER] + LOADED,
    env={'KUBE_CONTEXT': CONTEXT, 'KUBE_NAMESPACE': 'default', 'RESTART_DEPLOYMENT': 'vulnfeed', 'KIND_EXPERIMENTAL_PROVIDER': 'podman'},
    labels=['server'],
)
# serve starts with all its data: the data image is mounted read-only.
k8s_resource(
    'vulnfeed',
    objects=['vulnfeed-config:configmap'],
    port_forwards=[port_forward(18080, 8080, name='API')],
    resource_deps=['vulnfeed-images'],
    labels=['server'],
)

k8s_resource(
    'vulnfeed-client',
    port_forwards=[port_forward(3000, 8080, name='client')],
    resource_deps=['vulnfeed'],
    labels=['client'],
)

# Once serve and the client are up.
local_resource(
    'smoke',
    cmd='deploy/scripts/smoke.sh',
    env={'VULNFEED_SRC': VULNFEED_SRC, 'SDK_SRC': SDK_SRC},
    resource_deps=['vulnfeed', 'vulnfeed-client'],
    labels=['checks'],
)
