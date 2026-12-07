import { spawnSync } from 'node:child_process';
import { copyFileSync, mkdirSync } from 'node:fs';

function run([command, ...args]: string[], env = process.env) {
  const result = spawnSync(command, args, { stdio: 'inherit', env });
  if (result.error) throw result.error;
  if (result.status !== 0) process.exit(result.status ?? 1);
}

const dev = process.argv.includes('--dev');
const mac = process.platform === 'darwin';
const windows = process.platform === 'win32';
const bundle = 'bin/ProjectTracker.app/Contents';
const binaryDir = mac ? `${bundle}/MacOS` : 'bin';
const binary = `${binaryDir}/ProjectTracker${windows ? '.exe' : ''}`;

run(['bun', 'run', 'build'], { ...process.env, PAGES_SITE: 'http://localhost:4321', PAGES_BASE_PATH: '/' });
mkdirSync(binaryDir, { recursive: true });
run(['go', 'build', ...(!dev ? ['-tags', 'production', '-trimpath'] : []), '-o', binary, '.'], {
  ...process.env,
  CGO_ENABLED: '1',
  ...(mac ? {
    CGO_CFLAGS: '-mmacosx-version-min=12.0',
    CGO_LDFLAGS: '-mmacosx-version-min=12.0',
    MACOSX_DEPLOYMENT_TARGET: '12.0',
  } : {}),
});

if (mac) {
  mkdirSync(`${bundle}/Resources`, { recursive: true });
  copyFileSync('build/darwin/Info.plist', `${bundle}/Info.plist`);
  copyFileSync('build/darwin/icon.icns', `${bundle}/Resources/icon.icns`);
  run(['codesign', '--force', '--sign', '-', 'bin/ProjectTracker.app']);
}

console.log(mac ? 'bin/ProjectTracker.app' : binary);
if (dev) run([`./${binary}`]);
