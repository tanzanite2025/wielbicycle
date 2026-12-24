import { afterEach, describe, expect, it, vi } from 'vitest'
import { validateUploadFile } from '@/lib/uploadSpecs'
import {
  applyVisualShowcaseUploadToFormState,
  createVisualShowcaseHomeHeroAdministrationItemFormState,
  visualShowcaseHomeHeroAdministrationSavePayloadFromFormRow,
  visualShowcaseHomeHeroAdministrationValidationMessage,
} from './visualShowcaseFormState'

function mockBrowserDecodedImageDimensions(width: number, height: number) {
  vi.stubGlobal('Image', class {
    naturalWidth = width
    naturalHeight = height
    onload?: () => void

    set src(_source: string) {
      this.onload?.()
    }
  })
}

afterEach(() => vi.unstubAllGlobals())

describe('homepage hero image upload and editing', () => {
  it('accepts a 1600 × 900 upload and rejects a new 600 × 600 upload', async () => {
    const image = new File(['browser decodes this image'], 'hero.webp', { type: 'image/webp' })

    mockBrowserDecodedImageDimensions(1600, 900)
    await expect(validateUploadFile(image, 'visual_showcase_home_hero'))
      .resolves.toMatchObject({ ok: true, width: 1600, height: 900 })

    mockBrowserDecodedImageDimensions(600, 600)
    await expect(validateUploadFile(image, 'visual_showcase_home_hero'))
      .resolves.toMatchObject({ ok: false, errorCode: 'exactDimensions', width: 600, height: 600 })
  })

  it('preserves a saved square image on edit and uses the new dimensions after replacement', () => {
    const legacyRow = createVisualShowcaseHomeHeroAdministrationItemFormState(0, {
      id: 1,
      image_url: 'https://media.example.com/legacy.webp',
      storage_key: 'legacy.webp',
      title: 'Edited homepage title',
      alt_text: 'Wheelset detail',
      width: 600,
      height: 600,
    })

    expect(visualShowcaseHomeHeroAdministrationValidationMessage([legacyRow])).toBe('')
    expect(visualShowcaseHomeHeroAdministrationSavePayloadFromFormRow(legacyRow, 0)).toMatchObject({
      title: 'Edited homepage title',
      storage_key: 'legacy.webp',
      width: 600,
      height: 600,
    })

    const replacedRow = applyVisualShowcaseUploadToFormState(legacyRow, {
      image_url: 'https://media.example.com/horizontal.webp',
      thumbnail_url: 'https://media.example.com/horizontal-thumb.webp',
      storage_key: 'horizontal.webp',
      width: 1600,
      height: 900,
    })

    expect(visualShowcaseHomeHeroAdministrationValidationMessage([replacedRow])).toBe('')
    expect(visualShowcaseHomeHeroAdministrationSavePayloadFromFormRow(replacedRow, 0)).toMatchObject({
      title: 'Edited homepage title',
      storage_key: 'horizontal.webp',
      width: 1600,
      height: 900,
    })
  })
})
