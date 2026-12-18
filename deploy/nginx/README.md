# Nginx deployment

`weatherfusion.conf` reverse-proxies:

- `/api/` → backend at `http://127.0.0.1:8082` (SSE-friendly, buffering disabled)
- `/` → frontend at `http://127.0.0.1:3001`

## Setup

1. In the repository root on the server, point `docker-compose.yml` at the same
   published ports nginx expects, e.g. in root `.env`:

   ```dotenv
   BACKEND_PORT=8082
   FRONTEND_PORT=3001
   NEXT_PUBLIC_API_URL=https://weatherfusion.amirhosein.me
   ```

2. Install the site config:

   ```bash
   sudo cp deploy/nginx/weatherfusion.conf /etc/nginx/sites-available/weatherfusion.conf
   sudo ln -sf /etc/nginx/sites-available/weatherfusion.conf /etc/nginx/sites-enabled/weatherfusion.conf
   sudo nginx -t && sudo systemctl reload nginx
   ```

3. Enable HTTPS (certbot edits this block in place):

   ```bash
   sudo certbot --nginx -d weatherfusion.amirhosein.me
   ```

4. Make sure `TRUSTED_PROXIES` in the server's environment includes the proxy
   address nginx uses to reach the backend (the default covers localhost and
   Docker bridge networks). `X-Forwarded-For` is overwritten by nginx so clients
   cannot spoof their IP to bypass rate limits.
