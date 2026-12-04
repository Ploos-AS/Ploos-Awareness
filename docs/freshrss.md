# FreshRSS setup

1. Open <http://localhost:8081> on the deployment host. If you changed the
   host or port, use the configured address.
2. Run the install wizard. Choose your preferred supported language, choose
   SQLite, select form authentication, and create a dedicated administrator
   with a strong, unique password. The stack supplies no account or password.
3. Leave anonymous access disabled and sign in as the administrator.
4. Open subscription management and use the Import / Export screen to import
   [starter.opml](../packs/starter.opml). Review the feed categories and
   customize retention under archiving settings.

FreshRSS polls every 30 minutes at minute 7 and 37. The
[deployment guide](deployment.md) covers persistent volumes and backups.

## API access and authentication

Enable **Allow API access** in the authentication settings only if needed.
Set a separate API password in each client's FreshRSS user profile.
Use a non-admin user where practical.

- For Google Reader clients, append `/api/greader.php` to the FreshRSS
  origin and use the FreshRSS username and API password. Clients exchange
  them for an authentication token during sign-in.
  [Google Reader API](https://freshrss.github.io/FreshRSS/en/developers/06_GoogleReader_API.html)
- For Fever clients, append `/api/fever.php` and use the same type of
  API-specific credentials. The client derives Fever's API key.
  [Fever API](https://freshrss.github.io/FreshRSS/en/developers/06_Fever_API.html)

Keep credentials in client secret storage. Use the loopback connection,
a trusted tunnel, or authenticated HTTPS. Rotate API passwords separately
from login passwords.
