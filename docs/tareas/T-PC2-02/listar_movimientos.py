#!/usr/bin/env python3
"""Lista los movimientos de Mercado Pago desde el 1/12/2026, para validarlos a mano.

Solo lee. Muestra fecha, monto, sentido, tipo y número de operación.
No guarda nada ni imprime el token, nombres o correos.
"""
import datetime
import getpass
import json
import urllib.parse
import urllib.request

DESDE = "2026-12-01T00:00:00.000-03:00"
ARGENTINA = datetime.timezone(datetime.timedelta(hours=-3))
token = getpass.getpass("Token de Mercado Pago (no se ve al pegar): ").strip()


def consultar(url):
    pedido = urllib.request.Request(url, headers={"Authorization": "Bearer " + token})
    with urllib.request.urlopen(pedido, timeout=20) as respuesta:
        return json.load(respuesta, parse_float=str)


yo = str(consultar("https://api.mercadopago.com/users/me")["id"])
filas = []
offset, total = 0, 1
while offset < total:
    consulta = urllib.parse.urlencode({
        "range": "date_created", "begin_date": DESDE, "end_date": "NOW",
        "sort": "date_created", "criteria": "asc", "limit": 50, "offset": offset,
    })
    datos = consultar("https://api.mercadopago.com/v1/payments/search?" + consulta)
    total = datos["paging"]["total"]
    if not datos["results"]:
        break
    offset += len(datos["results"])
    for p in datos["results"]:
        cobra = str(p.get("collector_id") or (p.get("collector") or {}).get("id"))
        paga = str(p.get("payer_id") or (p.get("payer") or {}).get("id"))
        sentido = "ENTRA" if cobra == yo else "SALE" if paga == yo else "?"
        if p.get("operation_type") == "account_fund":
            tipo = "transferencia al CVU"
        else:
            tipo = f'{p.get("operation_type")} ({p.get("payment_type_id")})'
        fecha = datetime.datetime.fromisoformat(p["date_created"]).astimezone(ARGENTINA)
        filas.append((f"{fecha:%d/%m %H:%M}", str(p.get("transaction_amount")),
                      sentido, tipo, p.get("status"), str(p.get("id"))))

print("n | fecha (hora AR) | monto | sentido | tipo | estado | operación")
for n, fila in enumerate(filas, 1):
    print(n, *fila, sep=" | ")
print("total:", len(filas))
