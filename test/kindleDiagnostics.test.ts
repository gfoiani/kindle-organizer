import { afterEach, beforeEach, describe, expect, test } from 'vitest'
import { spawnSync } from 'child_process'
import { chmodSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'fs'
import { tmpdir } from 'os'
import path from 'path'

// The read-only diagnostic copied to a jb.sh Kindle as emergency.sh. It writes
// its report to /mnt/us, which must never happen while the Mac has the volume
// over USB: the report would land on a FAT the computer is also writing.
const SCRIPT = readFileSync(
  path.join(__dirname, '..', 'component', 'diagnostics', 'emergency.sh'),
  'utf8'
)

// /proc/mounts on the KT5 (FW 5.18.3) with the cable out, from the v3 report.
const BASE_US = '/dev/loop/0 /mnt/base-us vfat rw,noexec,noatime,nodiratime,fmask=0000,dmask=0000 0 0'
const US_FSP = 'fsp /mnt/us fuse.fsp rw,nosuid,nodev,noatime,user_id=0,group_id=0,allow_other 0 0'

let root: string

beforeEach(() => {
  root = mkdtempSync(path.join(tmpdir(), 'kindle-diagnostics-'))
})

afterEach(() => {
  rmSync(root, { recursive: true, force: true })
})

/** The script's `name() { … }` function, as written. */
function shellFunction(name: string): string {
  const match = SCRIPT.match(new RegExp(`^${name}\\(\\) \\{\\n[\\s\\S]*?\\n\\}`, 'm'))
  if (!match) throw new Error(`${name} is not defined in the diagnostic`)
  return match[0]
}

/** A stand-in lipc-get-prop: prints `output`, or fails when it is null. */
function fakeLipc(output: string | null): string {
  const bin = path.join(root, 'bin')
  const tool = path.join(bin, 'lipc-get-prop')
  spawnSync('mkdir', ['-p', bin])
  writeFileSync(
    tool,
    output === null
      ? '#!/bin/sh\necho "lipc: service unavailable" >&2\nexit 1\n'
      : `#!/bin/sh\nprintf '%s\\n' '${output}'\n`
  )
  chmodSync(tool, 0o755)
  return bin
}

/** Runs us_is_mine against the given mounts and driveModeState output. */
function usIsMine(mounts: string[], driveModeState: string | null): boolean {
  const mountsFile = path.join(root, 'mounts')
  writeFileSync(mountsFile, mounts.join('\n') + '\n')
  const fn = shellFunction('us_is_mine').replaceAll('/proc/mounts', mountsFile)
  const run = spawnSync('/bin/sh', ['-c', `${fn}\nus_is_mine`], {
    env: { PATH: `${fakeLipc(driveModeState)}:/usr/bin:/bin` },
    encoding: 'utf8'
  })
  return run.status === 0
}

describe('diagnostic emergency.sh', () => {
  test('is a valid shell script', () => {
    expect(spawnSync('sh', ['-n'], { input: SCRIPT }).status).toBe(0)
  })

  test('treats /mnt/us as the device’s when fsp is mounted read-write and drive mode is off', () => {
    expect(usIsMine([BASE_US, US_FSP], '0')).toBe(true)
  })

  test('does not while driveModeState reports USB drive mode, even with /mnt/us still mounted', () => {
    // fsp sits over /mnt/base-us: whether it stays mounted during an export is
    // unverified, so the mount alone cannot be trusted.
    expect(usIsMine([BASE_US, US_FSP], '1')).toBe(false)
  })

  test('does not when driveModeState cannot be read', () => {
    expect(usIsMine([BASE_US, US_FSP], null)).toBe(false)
  })

  test('does not when driveModeState is not a plain 0', () => {
    expect(usIsMine([BASE_US, US_FSP], 'unknown')).toBe(false)
  })

  test('does not when /mnt/us is not mounted', () => {
    expect(usIsMine([BASE_US], '0')).toBe(false)
  })

  test('does not when /mnt/us is mounted read-only', () => {
    expect(usIsMine([BASE_US, US_FSP.replace(' rw,', ' ro,')], '0')).toBe(false)
  })
})
