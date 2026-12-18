export function base64UrlToBuffer(value: string): ArrayBuffer {
  const padded = value.replace(/-/g, "+").replace(/_/g, "/") + "=".repeat((4 - (value.length % 4)) % 4)
  const binary = atob(padded)
  const bytes = new Uint8Array(binary.length)
  for (let i = 0; i < binary.length; i++) {
    bytes[i] = binary.charCodeAt(i)
  }
  return bytes.buffer
}

export function bufferToBase64Url(buffer: ArrayBuffer | Uint8Array): string {
  const bytes = buffer instanceof Uint8Array ? buffer : new Uint8Array(buffer)
  let binary = ""
  for (let i = 0; i < bytes.byteLength; i++) {
    binary += String.fromCharCode(bytes[i])
  }
  return btoa(binary).replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/g, "")
}

export function isWebAuthnSupported(): boolean {
  return (
    typeof window !== "undefined" &&
    typeof window.PublicKeyCredential !== "undefined" &&
    typeof navigator !== "undefined" &&
    typeof navigator.credentials !== "undefined"
  )
}

export function suggestDeviceLabel(): string {
  if (typeof navigator === "undefined") return "My Passkey"
  const ua = navigator.userAgent || ""
  if (/iPhone/i.test(ua)) return "iPhone"
  if (/iPad/i.test(ua)) return "iPad"
  if (/Android/i.test(ua)) return "Android"
  if (/Windows/i.test(ua)) return "Windows Hello"
  if (/Macintosh|Mac OS X/i.test(ua)) return "Mac Touch ID"
  if (/Linux/i.test(ua)) return "Linux Browser"
  return "My Passkey"
}

export async function runPasskeyLogin(rawOptions: any): Promise<any> {
  if (!isWebAuthnSupported()) {
    throw new Error("Passkeys (WebAuthn) are not supported in this browser or require HTTPS.")
  }
  const publicKeySrc = rawOptions?.publicKey ?? rawOptions
  const publicKey: PublicKeyCredentialRequestOptions = {
    ...publicKeySrc,
    challenge: base64UrlToBuffer(publicKeySrc.challenge),
    allowCredentials: Array.isArray(publicKeySrc.allowCredentials)
      ? publicKeySrc.allowCredentials.map((cred: any) => ({
          ...cred,
          id: base64UrlToBuffer(cred.id),
        }))
      : undefined,
  }

  const assertion = (await navigator.credentials.get({ publicKey })) as PublicKeyCredential | null
  if (!assertion) {
    throw new Error("Passkey sign-in was cancelled.")
  }
  const resp = assertion.response as AuthenticatorAssertionResponse
  return {
    id: assertion.id,
    rawId: bufferToBase64Url(assertion.rawId),
    type: assertion.type,
    authenticatorAttachment: (assertion as any).authenticatorAttachment ?? undefined,
    clientExtensionResults: assertion.getClientExtensionResults(),
    response: {
      authenticatorData: bufferToBase64Url(resp.authenticatorData),
      clientDataJSON: bufferToBase64Url(resp.clientDataJSON),
      signature: bufferToBase64Url(resp.signature),
      userHandle: resp.userHandle ? bufferToBase64Url(resp.userHandle) : undefined,
    },
  }
}

export async function runPasskeyRegistration(rawOptions: any): Promise<any> {
  if (!isWebAuthnSupported()) {
    throw new Error("Passkeys (WebAuthn) are not supported in this browser or require HTTPS.")
  }
  const publicKeySrc = rawOptions?.publicKey ?? rawOptions
  const publicKey: PublicKeyCredentialCreationOptions = {
    ...publicKeySrc,
    challenge: base64UrlToBuffer(publicKeySrc.challenge),
    user: {
      ...publicKeySrc.user,
      id: base64UrlToBuffer(publicKeySrc.user.id),
    },
    excludeCredentials: Array.isArray(publicKeySrc.excludeCredentials)
      ? publicKeySrc.excludeCredentials.map((cred: any) => ({
          ...cred,
          id: base64UrlToBuffer(cred.id),
        }))
      : undefined,
  }

  const credential = (await navigator.credentials.create({ publicKey })) as PublicKeyCredential | null
  if (!credential) {
    throw new Error("Passkey registration was cancelled.")
  }
  const resp = credential.response as AuthenticatorAttestationResponse
  const transports = typeof resp.getTransports === "function" ? resp.getTransports() : undefined
  return {
    id: credential.id,
    rawId: bufferToBase64Url(credential.rawId),
    type: credential.type,
    authenticatorAttachment: (credential as any).authenticatorAttachment ?? undefined,
    clientExtensionResults: credential.getClientExtensionResults(),
    response: {
      attestationObject: bufferToBase64Url(resp.attestationObject),
      clientDataJSON: bufferToBase64Url(resp.clientDataJSON),
      transports,
    },
  }
}
