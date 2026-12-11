# Multiplying is instant. Un-multiplying (factoring) is not.
# Each line multiplies two random primes, then factors the product.
#
# Factoring times jump around from run to run, because the methods
# involved depend partly on luck, but the trend is up. The last line
# usually takes a few seconds. Add 80 to SIZES for a 160-bit product,
# which took anywhere from 40 seconds to 2 minutes in testing.
#
# For scale: a real RSA key's modulus is 2048 bits or more.
import time

from sympy import factorint, randprime

SIZES = (32, 48, 64, 72)  # bits per prime

for bits in SIZES:
    p = randprime(2 ** (bits - 1), 2**bits)
    q = randprime(2 ** (bits - 1), 2**bits)

    start = time.perf_counter()
    n = p * q
    multiply_time = time.perf_counter() - start

    start = time.perf_counter()
    factorint(n)
    factor_time = time.perf_counter() - start

    print(
        f"{2 * bits:3}-bit product ({len(str(n)):2} digits): "
        f"multiply {multiply_time * 1e6:4.1f} µs, factor {factor_time:7.3f} s",
        flush=True,
    )
