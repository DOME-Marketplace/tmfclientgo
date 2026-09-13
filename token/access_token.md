# Request an Access Token using a Client Assertion

This document specifies how to request an access token using a client assertion, including the structure and generation process for the Client Assertion used to authenticate against the Token Endpoint. This assertion follows the **JSON Web Token (JWT) Profile for OAuth 2.0 Client Authentication** ([RFC 7523](https://datatracker.ietf.org/doc/html/rfc7523)).

**RFC 7521** defines generic HTTP parameters for transporting assertions during interactions with a token endpoint. This document defines specific parameters and treatments of those parameters for use when authentication to the DOME TM Forum APIs.

The authentication mechanism uses a nested JWT structure. A "Client Assertion" is sent to the token endpoint. This assertion must include a specific claim, `vp_token`, which contains a Base64URL-encoded string representation of a "Verifiable Presentation Token".

## 1. Client Assertion

The Client Assertion must be a signed JSON Web Signature (JWS) as defined in [RFC 7515](https://datatracker.ietf.org/doc/html/rfc7515).

### 1.1 Header

- **alg**: MUST be `ES256` (ECDSA using P-256 and SHA-256).
- **kid**: The Key ID, which MUST be the `did:key` of the client (the machine calling the `/token` endpoint).
- **typ**: MUST be `JWT`.

### 1.2 Payload (Claims)

The payload MUST contain the following claims as defined in [RFC 7519](https://datatracker.ietf.org/doc/html/rfc7519#section-4.1) and [RFC 7523 Section 3](https://datatracker.ietf.org/doc/html/rfc7523#section-3):

- **iss** (Issuer): The unique identifier of the client (the machine calling the `/token` endpoint). In our case, the `did:key` of the caller.
- **sub** (Subject): The unique identifier of the client (usually the same as `iss`).
- **aud** (Audience): The URL of the Token Endpoint. In our case, the Verifier's Token Endpoint.
- **exp** (Expiration Time): The time after which the JWT MUST NOT be accepted.
- **iat** (Issued At): The time at which the JWT is issued.
- **nbf** (Not Before): The time before which the JWT MUST NOT be accepted.
- **jti** (JWT ID): A unique identifier of the token.
- **vp_token**: A Base64URL-encoded string of the signed **Verifiable Presentation Token** (see Section 2).

## 2. `vp_token`: Verifiable Presentation Token

The `vp_token` claim contains a second signed JWT.

### 2.1 Header

- **alg**: MUST be `ES256`.
- **kid**: The Key ID. In our case, it is the `did:key` of the client.

### 2.2 Payload (Claims)

- **iss** (Issuer): The unique identifier of the client. In our case, it is the `did:key` of the client.
- **aud** (Audience): The URL of the Verifier.
- **exp**, **iat**, **nbf**, **jti**: Standard JWT claims.
- **nonce**: A unique string value to mitigate replay attacks.
- **vp**: A Verifiable Presentation object as defined by the [W3C Verifiable Credentials Data Model](https://www.w3.org/TR/vc-data-model/).
    - **@context**: MUST include `https://www.w3.org/2018/credentials/v1`.
    - **type**: MUST include `VerifiablePresentation`.
    - **holder**: The DID of the client.
    - **verifiableCredential**: An array containing one or more Base64URL-encoded string representation of the Verifiable Credential(s) being presented (e.g., the LEARCredentialMachine).

## 3. The LEARCredentialMachine

The specific type of Verifiable Credential used in this process is the **LEARCredentialMachine**. It is used within the eIDAS framework to delegate specific powers to machines or workloads operated by a legal person (organization).

You need to have a valid LEARCredentialMachine to request an access token. The issuance process of LEARCredentialMachine is out of scope of this document.

### 3.1 Simplified LEARCredentialMachine example
The example below only shows the relevant parts of the LEARCredentialMachine.

```json
{
  "sub": "did:key:zDnaeajw...",
  "iss": "did:elsi:VATES-B60645900",
  "vc": {
    "type": ["LEARCredentialMachine", "VerifiableCredential"],
    "credentialSubject": {
      "mandate": {
        "mandator": { "organizationIdentifier": "VATES-B60645900", "organization": "ALTIA CONSULTORES SA" },
        "mandatee": { "id": "did:key:zDnaeajw..." },
        "power": [
          { 
            "domain": "DOME", 
            "function": "Onboarding", 
            "action": ["Execute"] 
          },
          { 
            "domain": "DOME", 
            "function": "ProductOffering", 
            "action": ["Create", "Update", "Delete"] 
          }
        ]
      }
    }
  }
}
```

## 4. Request the Access Token

Once the Client Assertion is generated, it is used to request an access token from the OAuth 2.0 Token Endpoint.

### 4.1 HTTP Request
The request MUST be a `POST` request with the `application/x-www-form-urlencoded` content type.

**Endpoint URL**: Provided by the verifier (e.g., `https://tmf.sbx.evidenceledger.eu/token` for the sandox environment of DOME).

**Headers**:
```http
Content-Type: application/x-www-form-urlencoded
```

**Body Parameters**:
- `grant_type`: MUST be `client_credentials`.
- `client_id`: The DID of the client (the same used in `iss` and `sub`, which is the `did:key` of the machine).
- `client_assertion_type`: MUST be `urn:ietf:params:oauth:client-assertion-type:jwt-bearer`.
- `client_assertion`: The final signed string of the **Outer JWT (Client Assertion)**.

### 4.2 Example Request Body
```text
client_id=did:key:zDnae...&
grant_type=client_credentials&
client_assertion_type=urn:ietf:params:oauth:client-assertion-type:jwt-bearer&
client_assertion=eyJhbGciOiJFUzI1NiIs...
```

### 4.3 Response
A successful response returns an `application/json` body containing the access token. Example:

```json
{
  "access_token": "eyJhbGciOiJSUzI1NiIs...",
  "token_type": "Bearer",
  "expires_in": 3600
}
```

## 5. Generation Summary

1.  **Construct the VP**: Assemble the Verifiable Presentation including the LEARCredentialMachine.
2.  **Generate VP Token (Inner JWT)**: Sign the VP as a JWT using `ES256`.
3.  **Encode VP Token**: Base64URL-encode the signed inner JWT string.
4.  **Generate Client Assertion (Outer JWT)**: Place the encoded VP Token in the `vp_token` claim and sign using `ES256`.
5.  **Request Token**: Send the Client Assertion to the Token Endpoint via a `POST` request.

## 6. Cryptographic Requirements

- **Signing Algorithm**: `ES256` ([RFC 7518 Section 3.4](https://datatracker.ietf.org/doc/html/rfc7518#section-3.4)).
- **Encoding**: All Base64 encoding MUST follow the "base64url" alphabet and MUST omit any trailing padding (`=`) characters ([RFC 4648 Section 5](https://datatracker.ietf.org/doc/html/rfc4648#section-5)).
