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

  it('flags plain HTTP everywhere else, LAN addresses included', () => {
    for (const hostname of [
      '203.0.113.7',
      '192.168.1.20',
      'nofx.example.com',
      '127.0.0.1.example.com',
      'localhost.example.com',
    ]) {
      expect(isInsecureRemoteOrigin({ protocol: 'http:', hostname })).toBe(true)
    }
  })

  it('accepts loopback hosts with a trailing dot (FQDN notation)', () => {
    for (const hostname of ['localhost.', '127.0.0.1.', 'app.localhost.']) {
      expect(isInsecureRemoteOrigin({ protocol: 'http:', hostname })).toBe(
        false
      )
    }
  })

  it('still flags non-loopback hosts with a trailing dot', () => {
    for (const hostname of [
      'localhost.example.com.',
      '127.0.0.1.example.com',
      '203.0.113.7.',
    ]) {
      expect(isInsecureRemoteOrigin({ protocol: 'http:', hostname })).toBe(true)
    }
  })

  it('HTTPS is unaffected by trailing dot', () => {
    expect(
      isInsecureRemoteOrigin({ protocol: 'https:', hostname: 'localhost.' })
    ).toBe(false)
    expect(
      isInsecureRemoteOrigin({ protocol: 'https:', hostname: 'example.com.' })
    ).toBe(false)
  })
})
