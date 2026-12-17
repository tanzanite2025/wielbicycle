'use strict';

const assert = require('node:assert/strict');
const { spawnSync } = require('node:child_process');
const fs = require('node:fs');
const path = require('node:path');
const { test } = require('node:test');

const repositoryDirectory = path.resolve(__dirname, '..');
const deploymentScript = fs.readFileSync(path.join(repositoryDirectory, 'deploy.sh'), 'utf8');
const bashExecutable = process.platform === 'win32' ? 'C:/Program Files/Git/bin/bash.exe' : 'bash';

test('Wielbicycle launchers explicitly select their production or development Compose project', () => {
  for (const relativePath of ['deploy.sh', 'deployment/verify-vps-release-boundary.sh']) {
    const contents = fs.readFileSync(path.join(repositoryDirectory, relativePath), 'utf8');
    assert.match(contents, /docker compose --project-name wielbicycle-commerce /);
  }
  for (const relativePath of ['start-dev.ps1', 'go-backend/Makefile', 'go-backend/scripts/dev-setup.sh', 'go-backend/scripts/setup-dev.sh']) {
    const contents = fs.readFileSync(path.join(repositoryDirectory, relativePath), 'utf8');
    const composeCommands = contents.match(/^.*docker compose.*$/gm).filter(line => !line.includes('version') && !line.trimStart().startsWith('log '));
    for (const command of composeCommands) assert.match(command, /docker compose --project-name wielbicycle-dev /);
  }
});

test('Wielbicycle Compose resource defaults include the project name', () => {
  for (const [relativePath, expectedProjectName] of [['compose.prod.yml', 'wielbicycle-commerce'], ['docker-compose.yml', 'wielbicycle-dev']]) {
    const contents = fs.readFileSync(path.join(repositoryDirectory, relativePath), 'utf8');
    assert.ok(contents.startsWith('name: ' + expectedProjectName));
    assert.doesNotMatch(contents, /^\s+container_name:/m);
  }
  for (const relativePath of ['compose.prod.yml', 'compose.local-computer-backup-maintenance.yml', 'deployment/redis-sentinel.compose.yml']) {
    const contents = fs.readFileSync(path.join(repositoryDirectory, relativePath), 'utf8');
    for (const [, fallbackName] of contents.matchAll(/\$\{[A-Z_0-9]+:-([^}]+)\}/g)) {
      if (fallbackName.includes('commerce-platform') || fallbackName.includes('-data')) {
        assert.ok(fallbackName.startsWith('wielbicycle-'), relativePath + ' has a generic resource default');
      }
    }
    assert.doesNotMatch(contents, /shared-edge/);
  }
  const environmentExample = fs.readFileSync(path.join(__dirname, 'production.env.example'), 'utf8');
  assert.match(environmentExample, /^EDGE_GATEWAY_CONTAINER=wielbicycle-edge-gateway-gateway-1\r?$/m);
  assert.match(environmentExample, /^EDGE_GATEWAY_ROUTE_FILE=\/var\/lib\/wielbicycle-commerce\/edge-gateway\/generated\/wielbicycle-commerce\.caddy\r?$/m);
  const gatewayConfiguration = fs.readFileSync(path.join(__dirname, 'edge/wielbicycle-commerce-gateway.caddy'), 'utf8');
  assert.match(gatewayConfiguration, /import \/etc\/caddy\/generated\/wielbicycle-commerce\.caddy/);
  assert.doesNotMatch(gatewayConfiguration, /import .*\*/);
});

test('Wielbicycle gateway ownership is verified before release mutations', () => {
  const ownershipCheck = deploymentScript.indexOf('\nverify_wielbicycle_edge_gateway_compose_project_ownership\n');
  assert.ok(ownershipCheck > 0);
  assert.ok(ownershipCheck < deploymentScript.indexOf('git fetch'));
  assert.ok(ownershipCheck < deploymentScript.indexOf('"${compose[@]}" up'));
  assert.match(deploymentScript, /publish_edge_route\(\) \{[\s\S]*?verify_wielbicycle_edge_gateway_compose_project_ownership \|\| return 1/);
});

test('resolved Wielbicycle production resources ignore an unrelated ambient Compose project name', () => {
  const result = spawnSync('docker', [
    'compose', '--project-name', 'wielbicycle-commerce',
    '--env-file', path.join(__dirname, 'production.env.example'),
    '-f', path.join(repositoryDirectory, 'compose.prod.yml'),
    '-f', path.join(__dirname, 'redis-sentinel.compose.yml'),
    'config', '--format', 'json',
  ], {
    encoding: 'utf8',
    timeout: 30000,
    env: {
      ...process.env,
      COMPOSE_PROJECT_NAME: 'another-project',
      REDIS_SENTINEL_PASSWORD: 'synthetic-wielbicycle-sentinel-password',
      REDIS_MASTER_NAME: 'wielbicycle-commerce-redis-primary',
    },
  });
  assert.equal(result.status, 0, result.stderr);
  const configuration = JSON.parse(result.stdout);
  assert.equal(configuration.name, 'wielbicycle-commerce');
  for (const resource of [...Object.values(configuration.volumes), ...Object.values(configuration.networks)]) {
    assert.ok(resource.name.startsWith('wielbicycle-'), 'resolved resource has an unrelated project name');
  }
  assert.equal(configuration.networks.edge.name, 'wielbicycle-commerce-edge');
  for (const serviceName of ['redis-sentinel-1', 'redis-sentinel-2', 'redis-sentinel-3']) {
    const sentinel = configuration.services[serviceName];
    assert.equal(sentinel.environment.REDIS_MASTER_NAME, configuration.services.api.environment.REDIS_MASTER_NAME);
    assert.match(sentinel.command.join(' '), /sentinel monitor \$\$\{REDIS_MASTER_NAME\}/);
    assert.doesNotMatch(sentinel.command.join(' '), /mymaster/);
  }
});

test('Wielbicycle Ops metadata migration preserves record IDs and other projects', () => {
  const pythonCommand = process.platform === 'win32' ? 'py' : 'python3';
  const pythonArguments = process.platform === 'win32' ? ['-3', '-'] : ['-'];
  const migrationValidation = `
import pathlib
import sqlite3
import sys

database = sqlite3.connect(':memory:')
database.create_function('NOW', 0, lambda: '2026-12-17')
database.executescript('''
CREATE TABLE ops_project_bindings (
    id INTEGER PRIMARY KEY, name TEXT UNIQUE, vps_binding_id INTEGER,
    compose_project_name TEXT, environment TEXT, gateway_network TEXT,
    networks TEXT, updated_at TEXT, deleted_at TEXT
);
CREATE TABLE ops_vps_bindings (
    id INTEGER PRIMARY KEY, name TEXT UNIQUE, updated_at TEXT, deleted_at TEXT
);
CREATE TABLE ops_network_rules (
    id INTEGER PRIMARY KEY, name TEXT, project_binding_id INTEGER,
    vps_binding_id INTEGER, target TEXT, notes TEXT, updated_at TEXT, deleted_at TEXT
);
INSERT INTO ops_project_bindings VALUES
    (1, 'commerce-platform', 11, 'wielbicycle-commerce', 'production', 'shared-edge', 'db, shared-edge', NULL, NULL),
    (2, 'another-project', 12, 'another-project', 'production', 'shared-edge', 'db, shared-edge', NULL, NULL);
INSERT INTO ops_vps_bindings VALUES
    (11, 'Hostinger Production VPS', NULL, NULL),
    (12, 'another-project-vps', NULL, NULL);
INSERT INTO ops_network_rules VALUES
    (21, 'shared-edge to theme-web', 1, 11, 'theme-web:8080', '', NULL, NULL),
    (22, 'shared-edge to theme-web', 2, 12, 'theme-web:8080', '', NULL, NULL),
    (23, 'Hostinger production ingress', NULL, 11, '', '', NULL, NULL),
    (24, 'Hostinger production ingress', NULL, 12, '', '', NULL, NULL);
''')
migration_directory = pathlib.Path(sys.argv[1])
up = (migration_directory / '514_namespace_wielbicycle_ops_project_gateway_and_vps_display_names.up.sql').read_text(encoding='utf8')
down = (migration_directory / '514_namespace_wielbicycle_ops_project_gateway_and_vps_display_names.down.sql').read_text(encoding='utf8')
other_project = database.execute('SELECT * FROM ops_project_bindings WHERE id = 2').fetchone()
other_vps = database.execute('SELECT * FROM ops_vps_bindings WHERE id = 12').fetchone()
other_rules = database.execute('SELECT * FROM ops_network_rules WHERE id IN (22, 24) ORDER BY id').fetchall()
for _ in range(2):
    database.executescript(up)
    assert database.execute('SELECT id, name, gateway_network, networks FROM ops_project_bindings WHERE id = 1').fetchone() == (1, 'wielbicycle-commerce', 'wielbicycle-commerce-edge', 'db, wielbicycle-commerce-edge')
    assert database.execute('SELECT name FROM ops_vps_bindings WHERE id = 11').fetchone()[0] == 'wielbicycle-production-vps'
    assert database.execute('SELECT name, target FROM ops_network_rules WHERE id = 21').fetchone() == ('wielbicycle-edge-to-web', 'wielbicycle-web:8080')
database.executescript(down)
assert database.execute('SELECT name, gateway_network FROM ops_project_bindings WHERE id = 1').fetchone() == ('commerce-platform', 'shared-edge')
assert database.execute('SELECT name FROM ops_vps_bindings WHERE id = 11').fetchone()[0] == 'Hostinger Production VPS'
assert database.execute('SELECT * FROM ops_project_bindings WHERE id = 2').fetchone() == other_project
assert database.execute('SELECT * FROM ops_vps_bindings WHERE id = 12').fetchone() == other_vps
assert database.execute('SELECT * FROM ops_network_rules WHERE id IN (22, 24) ORDER BY id').fetchall() == other_rules
`;
  const result = spawnSync(pythonCommand, [...pythonArguments, path.join(repositoryDirectory, 'go-backend/migrations')], {
    input: migrationValidation,
    encoding: 'utf8',
    timeout: 10000,
  });
  assert.equal(result.status, 0, result.stderr);
});

test('Wielbicycle gateway ownership rejects another Compose project or service', async t => {
  const ownershipFunction = deploymentScript.match(/verify_wielbicycle_edge_gateway_compose_project_ownership\(\) \{\r?\n[\s\S]*?^\}/m)[0].replace(/\r\n/g, '\n');
  const syntheticDockerInspection = `
set -euo pipefail
edge_gateway_container=synthetic-gateway
docker() {
  [[ "$1" == inspect ]] || return 97
  [[ "$4" == synthetic-gateway ]] || return 98
  if [[ "$3" == *State.Running* ]]; then
    printf '%s\\n' "$SYNTHETIC_GATEWAY_RUNNING"
  else
    printf '%s\\n' "$SYNTHETIC_GATEWAY_COMPOSE_IDENTITY"
  fi
}
${ownershipFunction}
verify_wielbicycle_edge_gateway_compose_project_ownership
`;
  for (const [identity, running, expectedSuccess] of [
    ['wielbicycle-edge-gateway/gateway', 'true', true],
    ['another-project/gateway', 'true', false],
    ['wielbicycle-edge-gateway/another-service', 'true', false],
    ['<no value>/<no value>', 'true', false],
    ['wielbicycle-edge-gateway/gateway', 'false', false],
  ]) {
    await t.test(identity + ', running=' + running, () => {
      const result = spawnSync(bashExecutable, ['-c', syntheticDockerInspection], {
        encoding: 'utf8',
        timeout: 10000,
        env: { ...process.env, SYNTHETIC_GATEWAY_RUNNING: running, SYNTHETIC_GATEWAY_COMPOSE_IDENTITY: identity },
      });
      assert.equal(result.status === 0, expectedSuccess, result.stderr);
      if (!expectedSuccess) assert.match(result.stderr, /ERR:/);
    });
  }
});
