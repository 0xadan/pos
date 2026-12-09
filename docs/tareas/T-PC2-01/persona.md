# [Persona] — T-PC2-01 Prueba de concepto de transferencias y preparación de cuentas MP

**Lo hace el Dueño.** Ningún agente simula este paso ni toca credenciales reales.

## Qué necesitás
- 1 cuenta real de Mercado Pago (la que vas a usar en el local) y su **Access Token de producción** (desde [Tus integraciones](https://www.mercadopago.com.ar/developers/panel/app) → tu aplicación → Credenciales de producción).
- Otra cuenta (banco o billetera externa, y opcionalmente otra cuenta de Mercado Pago) para enviar 1 o 2 transferencias chicas con centavos distintivos (ej. `$12,34` desde banco al CVU/alias y `$15,67` desde otra cuenta MP).
- Una terminal en Linux con `curl` y `python3` (no hace falta levantar el POS).
- Si vas a usar más de una cuenta MP al arrancar (pendiente 3 de 10.6), repetís el **Paso 3** en cada cuenta adicional.
- Tiempo estimado: 15–20 minutos.

---

## Paso 1 — Cargar el token en memoria (sin guardarlo en historial)

Abrí una terminal nueva y corré:

```bash
unset HISTFILE
read -r -s -p "Pegá el Access Token de producción de MP y apretá Enter: " MP_TOKEN
echo ""
export MP_TOKEN
```

*(No se va a ver nada mientras pegás; es a propósito.)*

---

## Paso 2 — Prueba de concepto: transferencias al CVU en `/v1/payments/search`

1. Desde un **banco o billetera externa** (no MP), transferí un monto chico y fácil de distinguir al CVU/alias de tu cuenta MP (por ejemplo, **`$12,34`**). Anotá la hora exacta.
2. *(Opcional pero recomendado)* Desde **otra cuenta de Mercado Pago**, transferí otro monto distinto (por ejemplo, **`$15,67`**). Anotá la hora exacta.
3. Esperá 20–30 segundos a que se acrediten en tu app de MP y corré este comando (consulta los últimos 30 pagos de las últimas 2 horas y muestra **solo campos técnicos sin datos personales**):

```bash
python3 - <<'PY'
import json, os, urllib.parse, urllib.request
from datetime import datetime, timedelta, timezone

tz_ar = timezone(timedelta(hours=-3))
ahora = datetime.now(tz_ar)
desde = ahora - timedelta(hours=2)
fmt = lambda dt: dt.strftime("%Y-%m-%dT%H:%M:%S.000-03:00")

params = urllib.parse.urlencode({
    "range": "date_created",
    "begin_date": fmt(desde),
    "end_date": fmt(ahora + timedelta(minutes=5)),
    "sort": "date_created",
    "criteria": "desc",
    "limit": "30",
    "offset": "0",
})
url = f"https://api.mercadopago.com/v1/payments/search?{params}"
req = urllib.request.Request(url, headers={"Authorization": f"Bearer {os.environ['MP_TOKEN']}"})
with urllib.request.urlopen(req, timeout=15) as r:
    data = json.loads(r.read().decode())

print("HTTP 200 | paging:", data.get("paging"))
for p in data.get("results", []):
    payer = p.get("payer") or {}
    payer_non_null = [k for k, v in payer.items() if v not in (None, "", {})]
    amt = p.get("transaction_amount")
    print(json.dumps({
        "id_tipo": type(p.get("id")).__name__,
        "tiene_id": p.get("id") is not None,
        "status": p.get("status"),
        "status_detail": p.get("status_detail"),
        "operation_type": p.get("operation_type"),
        "payment_type_id": p.get("payment_type_id"),
        "payment_method_id": p.get("payment_method_id"),
        "transaction_amount": amt,
        "amount_tipo": type(amt).__name__,
        "date_created": p.get("date_created"),
        "date_approved": p.get("date_approved"),
        "payer_campos_no_nulos": payer_non_null,
    }, ensure_ascii=False))
PY
```

4. Probá también si `/v1/payments/search` acepta el filtro `status=approved` como query param (para saber si filtramos en la URL o en Go):

```bash
curl -sS -o /dev/null -w "HTTP %{http_code}\n" -G 'https://api.mercadopago.com/v1/payments/search' \
  -H "Authorization: Bearer $MP_TOKEN" \
  --data-urlencode 'status=approved' \
  --data-urlencode 'limit=1'
```

---

## Paso 3 — Preparar Sucursal y Caja (v2) en cada cuenta MP

*(Repetir con el token de cada cuenta MP que vayas a usar en el local.)*

1. Obtener tu `mp_user_id`:

```bash
curl -sS 'https://api.mercadolibre.com/users/me' \
  -H "Authorization: Bearer $MP_TOKEN" | python3 -c "import sys,json; d=json.load(sys.stdin); print('mp_user_id:', d.get('id'))"
```

2. Ver si ya tenés sucursales creadas (reemplazá `USER_ID` por el número anterior):

```bash
USER_ID="REEMPLAZAR_POR_TU_MP_USER_ID"
curl -sS "https://api.mercadopago.com/users/${USER_ID}/stores/search" \
  -H "Authorization: Bearer $MP_TOKEN" | python3 -m json.tool
```

3. Si no tenés sucursal, creá una con los datos reales del local (**reemplazá todos los campos de `location`** — `street_number`, `street_name`, `city_name`, `state_name`, `latitude`, `longitude` — para evitar HTTP 400; `name` y `street_name` sin números ni símbolos raros; `external_id` alfanumérico, ej. `SUC001`):

```bash
curl -sS -X POST "https://api.mercadopago.com/users/${USER_ID}/stores" \
  -H 'Content-Type: application/json' \
  -H "Authorization: Bearer $MP_TOKEN" \
  -d '{
    "name": "Local Principal",
    "external_id": "SUC001",
    "location": {
      "street_number": "123",
      "street_name": "Calle Ejemplo",
      "city_name": "Ciudad",
      "state_name": "Provincia",
      "latitude": -34.603722,
      "longitude": -58.381592
    }
  }' | python3 -m json.tool
```

Anotá el `id` que devuelve (es tu `mp_store_id`, guardalo en un lugar privado fuera del repo).

4. Ver cajas v2 existentes:

```bash
curl -sS 'https://api.mercadopago.com/v2/pos' \
  -H "Authorization: Bearer $MP_TOKEN" | python3 -m json.tool
```

5. Si no tenés caja **o si las existentes no tienen `config.qr.operating_mode == "pdv"` y un `external_id` estrictamente alfanumérico** (un QR creado desde la app suele venir en modo `standalone` o sin `external_id`, lo que hace fallar `POST /v1/orders` en `mode: "dynamic"`), creá una nueva con `POST /v2/pos`.
   - `external_id`: **solo letras y números**, sin guiones ni espacios, máx. 40 caracteres.
   - `external_store_id`: debe coincidir con el `external_id` real de tu sucursal del paso 3.2/3.3 (si la sucursal ya existía sin `external_id`, usá `"store_id": "<mp_store_id>"` en su lugar).

```bash
curl -sS -X POST 'https://api.mercadopago.com/v2/pos' \
  -H 'Content-Type: application/json' \
  -H "Authorization: Bearer $MP_TOKEN" \
  -H "X-Idempotency-Key: $(cat /proc/sys/kernel/random/uuid)" \
  -d '{
    "name": "Caja Uno",
    "external_store_id": "SUC001",
    "external_id": "SUC001CAJA01",
    "config": {
      "qr": {
        "operating_mode": "pdv"
      }
    }
  }' | python3 -m json.tool
```

Anotá en tu cuaderno/gestor de contraseñas (fuera del repo) estos datos por cuenta para usarlos en `T-PC2-02`:
- `mp_user_id`
- `mp_store_id`
- `mp_external_pos_id` (ej. `SUC001CAJA01`)
- `alias` y `cvu` de la cuenta (se muestran al cliente en la pantalla de cobro por transferencia)

---

## Paso 4 — Limpiar la sesión

```bash
unset MP_TOKEN
exit
```

---

## Qué deberías ver
- **Si la PoC da positivo:** en el Paso 2.3 aparece un registro con el monto de la transferencia desde banco al CVU (`transaction_amount: 12.34`), `status: "approved"`, `tiene_id: true`, y algún `operation_type` / `payment_method_id` identificable.
- **Si la PoC da negativo:** la transferencia se acreditó en la app de MP pero **no aparece** en `results` de `/v1/payments/search` (o aparece tarde / sin forma de distinguirla). Eso también es un resultado válido y define que seguimos con el modo Manual (`RF-77`) y cancelamos `T-PC2-05`.
- **Paso 3:** `POST /users/{id}/stores` y `POST /v2/pos` devuelven HTTP `200`/`201` con `id` y `external_id`.

## Qué anotar y devolver
Pasame por chat solo esto (ya saneado):
1. La salida completa del script del **Paso 2.3** (no trae tokens ni datos personales) y aclarar cuál monto fue banco→CVU y cuál fue MP→MP (si hiciste ambas), más cuántos segundos tardó en aparecer.
2. El código HTTP del **Paso 2.4** (`status=approved`).
3. Si pudiste crear/verificar sucursal y caja v2 en el **Paso 3** y en **cuántas cuentas MP** (no hace falta pasar los IDs reales ni los tokens).

⚠️ **Nunca** pegues `MP_TOKEN`, correos, nombres de pagadores ni DNI/CUIT en el chat ni en el repositorio.

---

## Resultado (lo completa el agente con lo que informa el Dueño)
- Fecha: 2026-12-08
- Resultado: **PoC de transferencias POSITIVO.**
  - Transferencia 1 (billetera externa → CVU, `$12,34`): apareció en segundos en `GET /v1/payments/search` con `id` entero (`int`), `status: "approved"`, `status_detail: "accredited"`, `operation_type: "account_fund"`, `payment_type_id: "bank_transfer"`, `payment_method_id: "cvu"`, `transaction_amount: 12.34` (`float`), `date_created`/`date_approved` en `-04:00`, `payer` sin `first_name`/`last_name` (solo `id`, `email`, `identification`, `phone`).
  - Transferencia 2 (banco → CVU, `$10`): apareció en segundos con los mismos campos y `transaction_amount: 10` (`int`, sin decimales).
  - Verificación de datos del pagador (`search` y `GET /v1/payments/{id}`): confirmado que `payer` trae la propia cuenta receptora, `point_of_interaction.transaction_data.bank_info.payer` llega vacío (`{}`), `GET /v1/payments/{id}` no aporta claves extra, y cada transferencia sí trae `point_of_interaction.transaction_data.e2e_id` (código COELSA de 22 caracteres) para desempatar junto con hora al segundo e ID.
  - Paso 2.4 (`status=approved` como query param): `HTTP 200`.
  - Paso 3 (crear sucursal y caja v2 en las cuentas MP del local): el Dueño eligió cerrar `T-PC2-01` con la PoC validada y ejecutar el Paso 3 en las cuentas definitivas del local al cargarlas en `T-PC2-02`.
