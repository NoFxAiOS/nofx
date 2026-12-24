import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { copyWithToast } from './clipboard'
import { notify } from './notify'

vi.mock('./notify', () => ({
  notify: {
    success: vi.fn(),
    error: vi.fn(),
  },
}))

describe('copyWithToast', () => {
  const originalClipboard = typeof navigator !== 'undefined' ? navigator.clipboard : undefined
  const originalExecCommand = typeof document !== 'undefined' ? document.execCommand : undefined

  beforeEach(() => {
    vi.clearAllMocks()
    vi.spyOn(console, 'error').mockImplementation(() => {})
    
    if (typeof navigator !== 'undefined') {
      Object.defineProperty(navigator, 'clipboard', {
        value: undefined,
        configurable: true,
      })
    }
    
    if (typeof document !== 'undefined') {
      document.execCommand = vi.fn()
    }
  })

  afterEach(() => {
    if (typeof navigator !== 'undefined') {
      Object.defineProperty(navigator, 'clipboard', {
        value: originalClipboard,
        configurable: true,
      })
    }
    if (typeof document !== 'undefined') {
      document.execCommand = originalExecCommand as any
    }
    vi.restoreAllMocks()
  })

  it('should use navigator.clipboard.writeText when available', async () => {
    const writeText = vi.fn().mockResolvedValue(undefined)
    Object.defineProperty(navigator, 'clipboard', {
      value: { writeText },
      configurable: true,
    })

    const result = await copyWithToast('hello')

    expect(result).toBe(true)
    expect(writeText).toHaveBeenCalledWith('hello')
    expect(notify.success).toHaveBeenCalledWith('Copied')
  })

  it('should use execCommand fallback when navigator.clipboard is unavailable', async () => {
    // @ts-ignore
    document.execCommand.mockReturnValue(true)
    
    const mockTextarea = document.createElement('textarea')
    const selectSpy = vi.spyOn(mockTextarea, 'select')
    const setSelectionRangeSpy = vi.spyOn(mockTextarea, 'setSelectionRange')
    vi.spyOn(document, 'createElement').mockReturnValue(mockTextarea)
    
    const appendChildSpy = vi.spyOn(document.body, 'appendChild')
    const removeChildSpy = vi.spyOn(document.body, 'removeChild')

    const result = await copyWithToast('hello fallback')

    expect(result).toBe(true)
    expect(document.execCommand).toHaveBeenCalledWith('copy')
    expect(appendChildSpy).toHaveBeenCalledWith(mockTextarea)
    expect(removeChildSpy).toHaveBeenCalledWith(mockTextarea)
    expect(selectSpy).toHaveBeenCalled()
    expect(setSelectionRangeSpy).toHaveBeenCalledWith(0, 14)
    expect(mockTextarea.readOnly).toBe(true)
    expect(notify.success).toHaveBeenCalledWith('Copied')
  })

  it('should return false and show error toast when execCommand returns false', async () => {
    // @ts-ignore
    document.execCommand.mockReturnValue(false)
    const appendChildSpy = vi.spyOn(document.body, 'appendChild')
    const removeChildSpy = vi.spyOn(document.body, 'removeChild')

    const result = await copyWithToast('hello failure')

    expect(result).toBe(false)
    expect(notify.error).toHaveBeenCalledWith('Copy failed')
    expect(notify.success).not.toHaveBeenCalled()
    expect(appendChildSpy).toHaveBeenCalled()
    expect(removeChildSpy).toHaveBeenCalled()
    // No textarea should be left behind in the DOM
    expect(document.body.querySelectorAll('textarea').length).toBe(0)
  })

  it('should return false and show error toast when execCommand throws', async () => {
    // @ts-ignore
    document.execCommand.mockImplementation(() => {
      throw new Error('unexpected error')
    })
    const appendChildSpy = vi.spyOn(document.body, 'appendChild')
    const removeChildSpy = vi.spyOn(document.body, 'removeChild')

    const result = await copyWithToast('hello error')

    expect(result).toBe(false)
    expect(notify.error).toHaveBeenCalledWith('Copy failed')
    expect(notify.success).not.toHaveBeenCalled()
    expect(appendChildSpy).toHaveBeenCalled()
    expect(removeChildSpy).toHaveBeenCalled()
    // No textarea should be left behind in the DOM
    expect(document.body.querySelectorAll('textarea').length).toBe(0)
  })

  it('should not leak the textarea when appendChild throws', async () => {
    // @ts-ignore
    document.execCommand.mockReturnValue(true)
    vi.spyOn(document.body, 'appendChild').mockImplementation(() => {
      throw new Error('append failed')
    })

    const result = await copyWithToast('hello append failure')

    expect(result).toBe(false)
    expect(notify.error).toHaveBeenCalledWith('Copy failed')
    expect(notify.success).not.toHaveBeenCalled()
    expect(document.body.querySelectorAll('textarea').length).toBe(0)
  })
})