# A KEM is not Diffie-Hellman: only ONE side makes a key pair.
from cryptography.hazmat.primitives.asymmetric import mlkem, x25519

# Diffie-Hellman (X25519): BOTH sides make a key pair and swap public keys.
alice = x25519.X25519PrivateKey.generate()
bob = x25519.X25519PrivateKey.generate()
alice_secret = alice.exchange(bob.public_key())
bob_secret = bob.exchange(alice.public_key())
print("X25519 secrets match:    ", alice_secret == bob_secret)

# KEM (ML-KEM-768): only ALICE makes a key pair.
alice_private = mlkem.MLKEM768PrivateKey.generate()
alice_public = alice_private.public_key()            # Alice sends this to Bob

bob_secret, ciphertext = alice_public.encapsulate()  # Bob makes a secret, sends the ciphertext back
alice_secret = alice_private.decapsulate(ciphertext) # Alice opens it
print("ML-KEM-768 secrets match:", alice_secret == bob_secret)
