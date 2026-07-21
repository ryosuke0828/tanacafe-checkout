stack: vue3+vite / go(gin+gorm) / mysql8 / docker-compose

decisions:
auth=jwt localStorage. guest: no DB row, JWT role=guest+random guestID, purchases.user_id=NULL/is_guest=true, excluded from ranking+blocked from ranking view.
paypay: settings kv table stores admin-set link, append ?amount= on checkout redirect (param name unverified/assumed).
migration: GORM AutoMigrate on boot + admin seed (bcrypt, config.InitialAdminEmail/Pass from env; email defaults to r.ikura@msp-lab.org per OVERVIEW.md, password has NO hardcoded default - empty INITIAL_ADMIN_PASSWORD triggers random generation logged once at boot, to avoid committing the real credential from OVERVIEW.md into source/compose files).
db pool capped SetMaxOpenConns(10)/Idle(5) - shared lab server, avoid resource hog.
https required: getUserMedia (camera) needs secure context on non-localhost origin. frontend/Dockerfile+docker-entrypoint-cert.sh auto-generate self-signed cert (SAN=$SERVER_HOST) on first boot into /etc/nginx/certs volume (persists across restarts). nginx redirects :80->:443. user must accept browser cert warning once per device.

schema:
users(id,email,password_hash,display_name,is_admin,created_at,updated_at)
products(id,barcode,name,price,created_at,updated_at)
purchases(id,user_id null,is_guest,product_id,product_name,amount,created_at)
settings(key pk,value)

status: full stack implemented+tested, committed locally (048b80a), push BLOCKED once by auto-mode credential-leak classifier (real admin pw was hardcoded as fallback default in config.go/.env.example/docker-compose.yml/README) - fixed by removing hardcoded pw defaults, added random-password-generation-if-unset in db.Migrate (logged once at boot). Re-push pending.
- backend: all handlers (auth,products,users,purchases,ranking,settings) + jwt middleware + router. go build/vet clean.
- frontend: vue3 views (Login,Scan[html5-qrcode],Checkout,Ranking,AdminProducts,AdminUsers,AdminSettings) + pinia(auth,checkout) + router guards(admin/noGuest). npm run build clean.
- docker: backend/Dockerfile, frontend/Dockerfile+nginx.conf+cert script, root docker-compose.yml (mysql/backend/frontend, logging max-size 10m/3 files, mem_limit set per service).
- verified via docker compose up + curl -k: login, admin CRUD create product, barcode lookup, paypay link setting, purchase->paypay_url generation, ranking monthly (guest correctly excluded+403 on ranking/admin routes). all passed.
- cleaned up test artifacts after verification: removed .env, docker-compose.override.yml (gitignored now), docker images/volumes from local test.

known limitations/todo for user:
- paypay link query param (?amount=) is an assumption, not verified against real paypay send-money link behavior - user should confirm with actual paypay link format.
- real device camera scan not tested (browser automation in this sandbox was broken/couldn't render any page incl. example.com, unrelated to app - verified via curl+build instead).
- self-signed cert warning must be accepted once per phone browser (documented in README).
- OVERVIEW.md itself still contains the real initial admin password in plaintext (pre-existing, from user's own prior commit 5b8ecd8 already on remote) - intentionally left untouched since it's the user's own requirements doc, not mine to edit.
