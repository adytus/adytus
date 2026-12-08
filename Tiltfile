config.define_bool('browsing')
options = config.parse()
browsing = options.get('browsing', False)

if browsing and not os.getenv('BROWSER_WORKER_TOKEN'):
    fail('Set BROWSER_WORKER_TOKEN in the environment before enabling browsing.')

docker_compose('compose.yaml', project_name='adytus', profiles=['browsing'] if browsing else [])
for service in ['postgres', 's3', 'ollama', 'searxng']:
    dc_resource(service, labels=['Infrastructure'])

api_deps = ['storage-ready', 'pyodide', 'backoffice']
if browsing:
    dc_resource('browser', labels=['Browser'])
    dc_resource('browser-egress', resource_deps=['browser'], labels=['Browser'])
    api_deps.append('browser-egress')

local_resource(
    'storage-ready',
    cmd='bash deploy/tilt/dev.sh wait-storage',
    deps=['compose.yaml', 'deploy/tilt/dev.sh'],
    resource_deps=['postgres', 's3'],
    labels=['Infrastructure'],
    allow_parallel=True,
)

local_resource(
    'ollama-model',
    cmd='docker compose -p adytus exec -T ollama ollama pull gemma3:270m',
    resource_deps=['ollama'],
    auto_init=False,
    trigger_mode=TRIGGER_MODE_MANUAL,
    labels=['Infrastructure'],
)

local_resource(
    'pyodide',
    cmd=['deno', 'run', '--allow-net', '--allow-read', '--allow-write', 'deploy/pyodide/fetch.ts', 'apps/api/.pyodide'],
    deps=['deploy/pyodide/fetch.ts'],
    labels=['Build'],
    allow_parallel=True,
)

local_resource(
    'backoffice-deps',
    cmd=['bun', 'install', '--frozen-lockfile'],
    dir='apps/backoffice',
    deps=['apps/backoffice/package.json', 'apps/backoffice/bun.lock'],
    labels=['Build'],
    allow_parallel=True,
)

local_resource(
    'backoffice',
    cmd=['bun', 'run', 'build'],
    dir='apps/backoffice',
    deps=['apps/backoffice/src', 'apps/backoffice/vite.config.ts', 'apps/backoffice/package.json',
          'apps/backoffice/bun.lock', 'apps/web/src/lib/components/Alert.svelte',
          'apps/web/src/lib/components/ModelIcon.svelte'],
    resource_deps=['backoffice-deps'],
    labels=['App'],
    allow_parallel=True,
    links=['http://localhost:5173/backoffice'],
)

local_resource(
    'api',
    cmd='mkdir -p .tilt.local && go build -o .tilt.local/api ./cmd/api',
    dir='apps/api',
    serve_cmd='bash ../../deploy/tilt/dev.sh api',
    serve_dir='apps/api',
    serve_env={'ADYTUS_TILT_BROWSING': '1' if browsing else '0'},
    deps=['apps/api/cmd', 'apps/api/internal', 'apps/api/go.mod', 'apps/api/go.sum',
          'apps/api/models.ollama.json', 'apps/api/models.nearai.json', 'apps/api/.env',
          'deploy/tilt/dev.sh'],
    resource_deps=api_deps,
    readiness_probe=probe(http_get=http_get_action(port=8080, path='/healthz')),
    labels=['App'],
    links=['http://localhost:8080/healthz'],
    allow_parallel=True,
)

local_resource(
    'web',
    cmd=['bun', 'install', '--frozen-lockfile'],
    dir='apps/web',
    serve_cmd='bun run dev --host 127.0.0.1 --port 5173 --strictPort',
    deps=['apps/web/package.json', 'apps/web/bun.lock'],
    resource_deps=['api'],
    readiness_probe=probe(http_get=http_get_action(port=5173, path='/')),
    labels=['App'],
    links=['http://localhost:5173'],
    allow_parallel=True,
)
