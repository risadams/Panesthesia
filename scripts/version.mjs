// The version of a build. A release is given its own; any other build gets the one after the latest
// release tag its commit comes from, so main never needs a bump (docs/RELEASING.md).
//
//   node scripts/version.mjs [--info FILE] [VERSION]
//
// It prints the version. With --info it also writes build/windows/info.json to FILE, with that
// version in it.

import { spawnSync } from 'node:child_process'
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

export const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')

/** The version in internal/version, what a build that nothing stamped says. */
export function sourceVersion() {
  const [, version] = fs.readFileSync(path.join(root, 'internal', 'version', 'version.go'), 'utf8').match(/var Version = "([^"]+)"/) ?? []
  if (!version) throw new Error('no Version in internal/version/version.go')
  return version
}

/** The version after a release tag, as a pre-release: v0.1.0 gives 0.1.1-dev. It's newer than that
 * release, and older than the next patch, minor or major one. null for anything but a release tag. */
export function nextDevVersion(tag) {
  const [whole, major, minor, patch] = tag.trim().match(/^v(\d+)\.(\d+)\.(\d+)$/) ?? []
  return whole ? `${major}.${minor}.${Number(patch) + 1}-dev` : null
}

/** The version of a build that isn't a release. Without a tag to go by it's internal/version's. */
export function devVersion(folder = root) {
  const said = spawnSync('git', ['describe', '--tags', '--abbrev=0', '--match', 'v[0-9]*', '--exclude', 'v*-*'], { cwd: folder, encoding: 'utf8' })
  return (said.status === 0 && nextDevVersion(said.stdout)) || sourceVersion()
}

/** The version to build: the one asked for, if it is one. */
export function versionToBuild(asked) {
  if (!asked) return devVersion()
  if (!/^\d+\.\d+\.\d+(-[0-9A-Za-z.-]+)?$/.test(asked)) throw new Error(`${asked} isn't a version, such as 0.1.0 or 0.2.0-rc.1`)
  return asked
}

/** What Windows shows of the program, from the text of build/windows/info.json. The two versions
 * that Windows compares are of numbers only, so they leave out what follows a "-". */
export function windowsInfo(text, version) {
  const info = JSON.parse(text)
  const numbers = version.split('-')[0]
  Object.assign(info.fixed, { file_version: numbers, product_version: numbers })
  for (const words of Object.values(info.info)) Object.assign(words, { FileVersion: version, ProductVersion: version })
  return JSON.stringify(info, null, '\t')
}

if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  const args = process.argv.slice(2)
  const file = args[0] === '--info' ? args.splice(0, 2)[1] : ''
  const version = versionToBuild(args[0])
  if (file) {
    fs.mkdirSync(path.dirname(path.resolve(file)), { recursive: true })
    fs.writeFileSync(file, windowsInfo(fs.readFileSync(path.join(root, 'build', 'windows', 'info.json'), 'utf8'), version))
  }
  console.log(version)
}
