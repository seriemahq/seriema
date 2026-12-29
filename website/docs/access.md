# Access and administration

## Sign in with another service

Under Settings, Access, turn on **OpenID Connect** (Okta, Keycloak, Google, Microsoft and others) or **GitHub**.

1. Set the public address under Settings, General.
2. At the provider, create an application and register the redirect address shown on the screen.
3. Paste the client ID and secret, then save. This needs `SERIEMA_SECRET_KEY`.

People are matched by the e-mail the provider has verified. New accounts are created only if you turn that on; on
GitHub that also requires a list of users or organizations.

With a provider on, the password form can be turned off. To turn it back on from the server:

```bash
docker compose exec seriema /seriema password-login on
```

## Command line

```bash
docker compose exec -it seriema /seriema add-user --name "Ana Souza" --email ana@example.com --admin
```

```bash
docker compose exec -it seriema /seriema set-password --email ana@example.com
```

The password is read from standard input. It shows as you type.

## Sessions, messages and reports

Each person sees and ends their sessions in their profile. Administrators find every message sent, and why one
failed, under Settings, Messages. The overview shows time to acknowledge, time to close and escalations, and exports
the alerts as CSV.
