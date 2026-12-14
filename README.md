# pr-check-demo

A public demo of the **Keytate pull request check** from [Keytate Fix](https://keytate.com/fix).

`main.go` is a minimal Go HTTPS server whose TLS key exchange is pinned to classical curves only
(`CurvePreferences: X25519, P-256`, with no hybrid post-quantum group). Keytate Fix reports that as
quantum-vulnerable key exchange. It is deliberate: this repository exists so the "Keytate" check run
can be seen on real pull requests.

This is not production code. Do not copy its TLS settings.
