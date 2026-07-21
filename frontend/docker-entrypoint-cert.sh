#!/bin/sh
# カメラ(getUserMedia)はブラウザのセキュアコンテキスト要件によりHTTPS必須のため、
# 初回起動時に自己署名証明書を生成する（証明書はボリュームに永続化し再起動しても同じ証明書を使う）。
set -e

CERT_DIR=/etc/nginx/certs
HOST=${SERVER_HOST:-localhost}

mkdir -p "$CERT_DIR"

if [ ! -f "$CERT_DIR/server.crt" ] || [ ! -f "$CERT_DIR/server.key" ]; then
  echo "[cert] SERVER_HOST=$HOST 向けの自己署名証明書を生成します"
  case "$HOST" in
    [0-9]*.[0-9]*.[0-9]*.[0-9]*)
      SAN="IP:$HOST,DNS:localhost,IP:127.0.0.1"
      ;;
    *)
      SAN="DNS:$HOST,DNS:localhost,IP:127.0.0.1"
      ;;
  esac
  openssl req -x509 -nodes -newkey rsa:2048 -days 3650 \
    -keyout "$CERT_DIR/server.key" -out "$CERT_DIR/server.crt" \
    -subj "/CN=$HOST" \
    -addext "subjectAltName=$SAN"
  echo "[cert] 証明書を作成しました: $CERT_DIR/server.crt"
else
  echo "[cert] 既存の証明書を使用します"
fi
