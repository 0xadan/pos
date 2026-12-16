#!/usr/bin/env python3
"""Cuenta qué clases de movimientos devuelve Mercado Pago en los últimos 90 días.

Solo lee. No guarda el token ni imprime nombres, montos, correos ni números.
"""
import collections
import getpass
import json
import urllib.parse
import urllib.request

token = getpass.getpass("Token de Mercado Pago (no se ve al pegar): ").strip()
pedido_yo = urllib.request.Request(
    "https://api.mercadopago.com/users/me", headers={"Authorization": "Bearer " + token})
with urllib.request.urlopen(pedido_yo, timeout=20) as respuesta:
    yo = str(json.load(respuesta)["id"])
cuenta = collections.Counter()
entradas = []
offset, total = 0, 1
while offset < total and offset < 1000:
    consulta = urllib.parse.urlencode({
        "range": "date_created", "begin_date": "NOW-90DAYS", "end_date": "NOW",
        "sort": "date_created", "criteria": "desc", "limit": 50, "offset": offset,
    })
    pedido = urllib.request.Request(
        "https://api.mercadopago.com/v1/payments/search?" + consulta,
        headers={"Authorization": "Bearer " + token},
    )
    with urllib.request.urlopen(pedido, timeout=20) as respuesta:
        datos = json.load(respuesta)
    total = datos["paging"]["total"]
    for p in datos["results"]:
        cobra = str(p.get("collector_id") or (p.get("collector") or {}).get("id"))
        paga = str(p.get("payer_id") or (p.get("payer") or {}).get("id"))
        if cobra == yo:
            sentido = "entra (paga la misma cuenta)" if paga == yo else "entra (paga otro)"
        else:
            sentido = "sale" if paga == yo else "no se sabe"
        clase = (sentido, p.get("operation_type"), p.get("payment_type_id"),
                 p.get("payment_method_id"), p.get("status"))
        cuenta[clase] += 1
        if sentido != "sale" and len(entradas) < 8:
            entradas.append((p.get("date_created", "")[:16], *clase))
    if not datos["results"]:
        break
    offset += len(datos["results"])

print("cantidad | sentido | operation_type | payment_type_id | payment_method_id | status")
for clave, n in cuenta.most_common():
    print(n, *clave, sep=" | ")
print("total informado por MP:", total)
print("\nÚltimos 8 que no son salidas (fecha y hora según MP, UTC-4):")
for fila in entradas:
    print(*fila, sep=" | ")
