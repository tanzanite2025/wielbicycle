import { readdir, writeFile } from 'node:fs/promises'
import { resolve } from 'node:path'

const memberAvatarPresetDirectory = resolve('public/member-avatar-presets')
const memberAvatarPresetManifestPath = resolve(memberAvatarPresetDirectory, 'member-avatar-presets-manifest.json')
const supportedMemberAvatarImageExtensions = new Set(['.avif', '.jpeg', '.jpg', '.png', '.webp'])

const directoryEntries = await readdir(memberAvatarPresetDirectory, { withFileTypes: true })
const avatarFileNames = directoryEntries
  .filter((entry) => entry.isFile())
  .map((entry) => entry.name)
  .filter((fileName) => {
    const extension = fileName.slice(fileName.lastIndexOf('.')).toLowerCase()
    return supportedMemberAvatarImageExtensions.has(extension)
      && /^[A-Za-z0-9][A-Za-z0-9._-]{0,79}$/.test(fileName.slice(0, fileName.lastIndexOf('.')))
  })
  .sort((firstFileName, secondFileName) => firstFileName.localeCompare(secondFileName))

await writeFile(
  memberAvatarPresetManifestPath,
  `${JSON.stringify({ avatars: avatarFileNames }, null, 2)}\n`,
  'utf8',
)
