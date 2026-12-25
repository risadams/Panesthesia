// Run with: node --test "scripts/*.test.mjs"
import assert from 'node:assert/strict'
import { execFileSync } from 'node:child_process'
import { mkdtempSync, readFileSync, rmSync } from 'node:fs'
import { tmpdir } from 'node:os'
import path from 'node:path'
import test from 'node:test'
import { devVersion, nextDevVersion, root, sourceVersion, versionToBuild, windowsInfo } from './version.mjs'

test('the version after a release is its next patch, as a pre-release', () => {
  assert.equal(nextDevVersion('v0.1.0'), '0.1.1-dev')
  assert.equal(nextDevVersion('v1.2.9\n'), '1.2.10-dev')
})

test('only a release tag has a version after it', () => {
  for (const tag of ['', 'v0.2.0-rc.1', '1.3.0', 'v1.3', 'v1.3.0.1', 'nightly']) assert.equal(nextDevVersion(tag), null, tag)
})

test('a build goes by the latest release its commit comes from', () => {
  const made = mkdtempSync(path.join(tmpdir(), 'panesthesia-version-'))
  const git = (...args) =>
    execFileSync('git', ['-c', 'user.name=Test', '-c', 'user.email=test@example.com', '-c', 'commit.gpgsign=false', '-c', 'tag.gpgsign=false', '-c', 'init.defaultBranch=main', ...args], { cwd: made, stdio: 'ignore' })
  const commit = () => git('commit', '--allow-empty', '-m', 'one more')
  try {
    git('init')
    commit()
    assert.equal(devVersion(made), sourceVersion(), 'before the first release')
    git('tag', 'v0.1.0')
    commit()
    assert.equal(devVersion(made), '0.1.1-dev')
    git('tag', 'v0.2.0-rc.1')
    commit()
    assert.equal(devVersion(made), '0.1.1-dev', 'a release candidate is no release')
    git('tag', '-a', 'v0.2.0', '-m', 'v0.2.0')
    assert.equal(devVersion(made), '0.2.1-dev')
  } finally {
    rmSync(made, { recursive: true, force: true })
  }
})

test('a release is built with its own version', () => {
  assert.equal(versionToBuild('0.1.0'), '0.1.0')
  assert.equal(versionToBuild('0.2.0-rc.1'), '0.2.0-rc.1')
  for (const wrong of ['v0.1.0', '0.1', '0.1.0 -X other=1', '"']) assert.throws(() => versionToBuild(wrong), /isn't a version/, wrong)
})

test('Windows is told the version, and compares its numbers', () => {
  const info = JSON.parse(windowsInfo(readFileSync(path.join(root, 'build', 'windows', 'info.json'), 'utf8'), '1.2.3-dev'))
  assert.deepEqual(info.fixed, { file_version: '1.2.3', product_version: '1.2.3' })
  assert.equal(info.info['0409'].ProductVersion, '1.2.3-dev')
  assert.equal(info.info['0409'].ProductName, 'Panesthesia')
})
