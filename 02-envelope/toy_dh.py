# Textbook Diffie-Hellman with tiny numbers. For learning only.

p, g = 23, 5                  # public: a prime and a generator

a = 6                         # Alice's secret
b = 15                        # Bob's secret

A = pow(g, a, p)              # Alice sends 5^6 mod 23
B = pow(g, b, p)              # Bob sends 5^15 mod 23
print(f"Alice sends {A}, Bob sends {B}")

alice_shared = pow(B, a, p)   # Alice computes B^a mod p
bob_shared = pow(A, b, p)     # Bob computes A^b mod p
print(f"Alice gets {alice_shared}, Bob gets {bob_shared}")
