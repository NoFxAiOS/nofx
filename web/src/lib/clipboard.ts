import { notify } from './notify'

/**
 * Copy text to clipboard and show a toast notification.
 */
export async function copyWithToast(text: string, successMsg = 'Copied') {
  try {
    if (navigator?.clipboard?.writeText) {
      await navigator.clipboard.writeText(text)
    } else {
      // Fallback: create temporary textarea for copy
      const el = document.createElement('textarea')
      try {
        el.value = text
        el.readOnly = true // Mobile Safari compatibility
        el.style.position = 'fixed'
        el.style.left = '-9999px'
        document.body.appendChild(el)
        el.select()
        el.setSelectionRange(0, text.length) // Mobile Safari compatibility
        const success = document.execCommand('copy')
        if (!success) {
          throw new Error('execCommand copy failed')
        }
      } finally {
        if (el.parentNode) {
          el.parentNode.removeChild(el)
        }
      }
    }
    notify.success(successMsg)
    return true
  } catch (err) {
    console.error('Clipboard copy failed:', err)
    notify.error('Copy failed')
    return false
  }
}

export default { copyWithToast }
