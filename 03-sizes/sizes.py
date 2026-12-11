# Why post-quantum crypto is a size problem, not a speed problem.
# Prints the real sizes of classical and post-quantum keys, ciphertexts and signatures.
from cryptography.hazmat.primitives.asymmetric import ed25519, mldsa, mlkem, x25519

# Key exchange
x = x25519.X25519PrivateKey.generate()
x_public = x.public_key().public_bytes_raw()

k = mlkem.MLKEM768PrivateKey.generate()
k_public = k.public_key().public_bytes_raw()
_, k_ciphertext = k.public_key().encapsulate()

# Signatures
message = b"release v1.2.3"

e = ed25519.Ed25519PrivateKey.generate()
e_public = e.public_key().public_bytes_raw()
e_signature = e.sign(message)

d = mldsa.MLDSA65PrivateKey.generate()
d_public = d.public_key().public_bytes_raw()
d_signature = d.sign(message)

print("KEY EXCHANGE          public key   what the other side sends back")
print(f"X25519 (classical)    {len(x_public):>6} B     {len(x_public):>6} B (its own public key)")
print(f"ML-KEM-768 (PQ)       {len(k_public):>6} B     {len(k_ciphertext):>6} B (a ciphertext)")
print()
print("SIGNATURES            public key   signature")
print(f"Ed25519 (classical)   {len(e_public):>6} B     {len(e_signature):>6} B")
print(f"ML-DSA-65 (PQ)        {len(d_public):>6} B     {len(d_signature):>6} B")
