#!/bin/bash
# ==============================================
# Inicialización de certificados Let's Encrypt
# Dominio: 1.modefo.lat
# VPS: 77.216.205.15
# ==============================================

set -e

DOMAIN="1.modefo.lat"
EMAIL="danraf77@gmail.com"
COMPOSE="docker compose"

echo ">>> Paso 1: Parando Nginx si está corriendo..."
$COMPOSE stop nginx-cdn-edge 2>/dev/null || true

echo ">>> Paso 2: Obteniendo certificado con Certbot standalone..."
echo "    (Certbot utiliza temporalmente el puerto 80)"

$COMPOSE run --rm -p 80:80 --entrypoint "" certbot \
  certbot certonly \
  --standalone \
  --email "$EMAIL" \
  --domain "$DOMAIN" \
  --agree-tos \
  --no-eff-email \
  --non-interactive \
  --keep-until-expiring

echo ">>> Paso 3: Levantando todos los servicios..."
$COMPOSE up -d

echo ">>> Paso 4: Validando configuración de Nginx..."
$COMPOSE exec -T nginx-cdn-edge nginx -t

echo ""
echo ">>> ¡Listo! HTTPS habilitado para $DOMAIN"
echo ">>> Verifica con: curl -I https://$DOMAIN/health"
