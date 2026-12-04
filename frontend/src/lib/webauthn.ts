// The browser side of FIDO2/WebAuthn: turns the options the server sends
// into what navigator.credentials expects, and the answer of the security
// key into JSON for the server. Binary values travel as base64url.

function toBytes(value: string): ArrayBuffer {
  const base64 = value.replace(/-/g, '+').replace(/_/g, '/')
  const raw = atob(base64 + '='.repeat((4 - (base64.length % 4)) % 4))
  const bytes = new Uint8Array(raw.length)
  for (let i = 0; i < raw.length; i++) bytes[i] = raw.charCodeAt(i)
  return bytes.buffer
}

function toBase64Url(buffer: ArrayBuffer | null): string | undefined {
  if (!buffer) return undefined
  let raw = ''
  for (const byte of new Uint8Array(buffer)) raw += String.fromCharCode(byte)
  return btoa(raw).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '')
}

interface Descriptor {
  id: string
  type: string
  transports?: string[]
}

/** The `options` of a login or registration step, as the server sends them. */
export interface WebAuthnOptions {
  publicKey: Record<string, unknown> & {
    challenge: string
    user?: { id: string; name: string; displayName: string }
    excludeCredentials?: Descriptor[]
    allowCredentials?: Descriptor[]
  }
}

const descriptors = (list?: Descriptor[]) =>
  list?.map((d) => ({ ...d, id: toBytes(d.id) })) as PublicKeyCredentialDescriptor[] | undefined

/** Whether this browser, on this page, can talk to a security key at all. */
export function webAuthnAvailable(): boolean {
  return window.isSecureContext && typeof window.PublicKeyCredential === 'function' && !!navigator.credentials
}

export const WEBAUTHN_UNAVAILABLE =
  'This browser cannot use security keys on this page. HookLine must be opened over HTTPS (or on localhost) in a current browser.'

/** Says in plain words why the browser did not return a credential. */
export function webAuthnErrorMessage(err: unknown): string {
  if (err instanceof DOMException) {
    if (err.name === 'NotAllowedError') return 'The security key was not used: the request was cancelled or timed out.'
    if (err.name === 'InvalidStateError') return 'This security key is already registered for your account.'
    if (err.name === 'SecurityError')
      return 'The browser refused the request: the address of this page does not match the domain HookLine is configured for (rp_id).'
    return `The browser could not use the security key (${err.name}).`
  }
  return err instanceof Error ? err.message : 'The security key could not be used.'
}

/** Registers a new credential on a security key. Resolves with the JSON the server verifies. */
export async function createCredential(options: WebAuthnOptions): Promise<unknown> {
  if (!webAuthnAvailable()) throw new Error(WEBAUTHN_UNAVAILABLE)
  const pk = options.publicKey
  const credential = (await navigator.credentials.create({
    publicKey: {
      ...pk,
      challenge: toBytes(pk.challenge),
      user: pk.user ? { ...pk.user, id: toBytes(pk.user.id) } : undefined,
      excludeCredentials: descriptors(pk.excludeCredentials),
    } as unknown as PublicKeyCredentialCreationOptions,
  })) as PublicKeyCredential | null
  if (!credential) throw new Error('The security key did not answer.')
  const response = credential.response as AuthenticatorAttestationResponse
  return {
    id: credential.id,
    rawId: toBase64Url(credential.rawId),
    type: credential.type,
    authenticatorAttachment: credential.authenticatorAttachment ?? undefined,
    response: {
      clientDataJSON: toBase64Url(response.clientDataJSON),
      attestationObject: toBase64Url(response.attestationObject),
      transports: typeof response.getTransports === 'function' ? response.getTransports() : undefined,
    },
    clientExtensionResults: {},
  }
}

/** Signs a login challenge with a registered security key. */
export async function getCredential(options: WebAuthnOptions): Promise<unknown> {
  if (!webAuthnAvailable()) throw new Error(WEBAUTHN_UNAVAILABLE)
  const pk = options.publicKey
  const credential = (await navigator.credentials.get({
    publicKey: {
      ...pk,
      challenge: toBytes(pk.challenge),
      allowCredentials: descriptors(pk.allowCredentials),
    } as unknown as PublicKeyCredentialRequestOptions,
  })) as PublicKeyCredential | null
  if (!credential) throw new Error('The security key did not answer.')
  const response = credential.response as AuthenticatorAssertionResponse
  return {
    id: credential.id,
    rawId: toBase64Url(credential.rawId),
    type: credential.type,
    authenticatorAttachment: credential.authenticatorAttachment ?? undefined,
    response: {
      clientDataJSON: toBase64Url(response.clientDataJSON),
      authenticatorData: toBase64Url(response.authenticatorData),
      signature: toBase64Url(response.signature),
      userHandle: toBase64Url(response.userHandle),
    },
    clientExtensionResults: {},
  }
}
