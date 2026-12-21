import { afterEach, describe, expect, it } from 'vitest'
import { CryptoService, diagnoseWebCryptoEnvironment } from './crypto'

const originalWindow = globalThis.window

afterEach(() => {
  if (originalWindow === undefined) {
    delete (globalThis as { window?: Window }).window
  } else {
    globalThis.window = originalWindow
  }
})

async function generateSpkiPem(): Promise<string> {
  const keyPair = await globalThis.crypto.subtle.generateKey(
    {
      name: 'RSA-OAEP',
      modulusLength: 2048,
      publicExponent: new Uint8Array([1, 0, 1]),
      hash: 'SHA-256',
    },
    true,
    ['encrypt', 'decrypt']
  )
  const spki = await globalThis.crypto.subtle.exportKey('spki', keyPair.publicKey)
  const base64 = btoa(String.fromCharCode(...new Uint8Array(spki)))
    .match(/.{1,64}/g)!
    .join('\n')
  return `-----BEGIN PUBLIC KEY-----\n${base64}\n-----END PUBLIC KEY-----`
}

describe('CryptoService.initialize', () => {
  it('does not cache an invalid PEM after import fails', async () => {
    const validPem = await generateSpkiPem()
    await CryptoService.initialize(validPem)

    await expect(CryptoService.initialize('invalid-pem')).rejects.toThrow(
      'Invalid PEM formatted public key'
    )
    await expect(CryptoService.initialize('invalid-pem')).rejects.toThrow(
      'Invalid PEM formatted public key'
    )

    const encrypted = await CryptoService.encryptSensitiveData('secret')
    expect(encrypted.ciphertext.length).toBeGreaterThan(0)
  })
})

describe('diagnoseWebCryptoEnvironment', () => {
  it('recognizes loopback hosts consistently with insecureOrigin', () => {
    for (const hostname of [
      'localhost',
      'LOCALHOST',
      'app.localhost',
      '127.0.0.1',
      '127.8.9.1',
      '[::1]',
      '::1',
    ]) {
      globalThis.window = {
        location: {
          protocol: 'http:',
          hostname,
          origin: `http://${hostname}:3000`,
        },
        crypto: globalThis.crypto,
        isSecureContext: true,
      } as unknown as Window
      expect(diagnoseWebCryptoEnvironment().isLocalhost).toBe(true)
    }
  })

  it('rejects non-loopback hosts', () => {
    for (const hostname of [
      '203.0.113.7',
      '192.168.1.20',
      'localhost.example.com',
      '127.0.0.1.example.com',
    ]) {
      globalThis.window = {
        location: {
          protocol: 'http:',
          hostname,
          origin: `http://${hostname}:3000`,
        },
        crypto: globalThis.crypto,
        isSecureContext: false,
      } as unknown as Window
      expect(diagnoseWebCryptoEnvironment().isLocalhost).toBe(false)
    }
  })
})
