import { describe, expect, it } from 'vitest'
import { isInsecureRemoteOrigin } from './insecureOrigin'

describe('isInsecureRemoteOrigin', () => {
  it('accepts HTTPS on any host', () => {
    expect(
      isInsecureRemoteOrigin({ protocol: 'https:', hostname: '203.0.113.7' })
    ).toBe(false)
  })

  it('accepts plain HTTP on loopback only', () => {
    for (const hostname of ['localhost', '127.0.0.1', '127.8.9.1', '[::1]']) {
      expect(isInsecureRemoteOrigin({ protocol: 'http:', hostname })).toBe(
        false
      )
    }
  })

  it('accepts trailing-dot loopback hosts on plain HTTP', () => {
    for (const hostname of ['localhost.', '127.0.0.1.', 'app.localhost.']) {
      expect(isInsecureRemoteOrigin({ protocol: 'http:', hostname })).toBe(
        false
      )
    }
  })

  it('flags plain HTTP everywhere else, LAN addresses included', () => {
    for (const hostname of [
      '203.0.113.7',
      '192.168.1.20',
      'nofx.example.com',
      '127.0.0.1.example.com',
      'localhost.example.com',
      'localhost.example.com.',
    ]) {
      expect(isInsecureRemoteOrigin({ protocol: 'http:', hostname })).toBe(true)
    }
  })
})
