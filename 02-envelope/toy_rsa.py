# Textbook RSA with tiny numbers. For learning only: real RSA uses
# 2048-bit-plus primes and padding (OAEP for encryption, PSS for signatures).

# Key generation
p, q = 61, 53                 # two secret primes
n = p * q                     # public modulus: 3233
phi = (p - 1) * (q - 1)       # secret: 3120
e = 17                        # public exponent
d = pow(e, -1, phi)           # private exponent: 2753

print(f"public key:  (n={n}, e={e})")
print(f"private key: d={d}")

# Encrypt with the PUBLIC key, decrypt with the PRIVATE key
message = 65
ciphertext = pow(message, e, n)
decrypted = pow(ciphertext, d, n)
print(f"encrypt {message} -> {ciphertext}, decrypt -> {decrypted}")

# Sign with the PRIVATE key, verify with the PUBLIC key
digest = 123                  # stand-in for a hash of the message
signature = pow(digest, d, n)
print(f"sign {digest} -> {signature}, verifies: {pow(signature, e, n) == digest}")
