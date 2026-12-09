#!/bin/sh
# Prima di servire: aspetta MySQL, applica le migrazioni, crea l'utente della dashboard, mette in cache la config.
set -e
cd /var/www/html
for i in $(seq 1 60); do
  php artisan migrate --force && break
  echo "MySQL non pronto ($i/60), riprovo fra 2 s"; sleep 2
done
php artisan db:seed --force
php artisan config:cache
php artisan route:cache
php artisan view:cache
chown -R www-data:www-data storage bootstrap/cache
exec "$@"
