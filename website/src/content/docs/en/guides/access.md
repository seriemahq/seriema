---
title: Access
description: "Single sign-on and sessions."
sidebar:
  order: 9
---

## Sign in with another service

Under **Settings → Access**, turn on **OpenID Connect** (Okta, Keycloak, Google, Microsoft and others) or **GitHub**.

![Access settings](../../../../assets/screens/en/access.png)

1. Set the public address under **Settings → General**.
2. At the provider, create an application and register the redirect address shown on the screen.
3. Paste the client ID and secret and save.

People are matched by the e-mail the provider has verified. New accounts are created only if you turn that on; on
GitHub that also requires a list of users or organizations.

With a provider on, the password form can be turned off. To turn it back on from the server:

```bash
docker compose exec seriema /seriema password-login on
```

## Sessions

Each person sees their sessions in **Profile** and ends the ones they do not recognize. Behind a reverse proxy, the
address shown is the proxy's.
