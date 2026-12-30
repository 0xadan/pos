"""Cierre Z en la PC: un celular tiene una venta a medio hacer (T-AND1-02, decisión P7 del Dueño, 2026-12-29).

Aprobadas por el Dueño el 2026-12-29.
Lámina de base: Z-Cierre-bloqueado-1920 («Todavía no se puede cerrar»); el motivo sale de «Cancelar el ticket» de la caja.

Uso: python3 -B gen.py   (escribe project/Z-Cierre-celular-*.dc.html)
Usa las piezas del lienzo (../src) sin tocarlas. Ver: make lienzo LIENZO=<esta carpeta> SALIDA=<carpeta> PANTALLAS="…".
"""
import os, sys
AQUI = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.join(AQUI, "..", "src"))
from cierres import *  # noqa: E402  piezas del lienzo
from caja import anot  # noqa: E402

ROJO_LLENO = f"background: {RED}; color: #fff; border: 1px solid {RED}"
CELULAR, TOTAL = "«Celular de Marta»", "$15.676,50"
PRODUCTOS = f"<b>3 productos ({TOTAL})</b>"
SIN_TICKET = dict(estado="vacio", total="$0", centro=f'<div style="height: 100%; display: flex; align-items: center; justify-content: center; color: {INK2}">Sin ticket abierto</div>')


def motivo():
    """El mismo «¿Por qué?» de «Cancelar el ticket» de la caja, con los mismos tres motivos."""
    return f'<div><div style="font-size: 12px; font-weight: 600; color: {INK2}">¿Por qué?</div>{radio("El cliente no lo lleva", True)}{radio("Error de carga")}{radio("Otro")}</div>'


def venta(_):
    m = modal("Todavía no se puede cerrar",
              aviso("err", f"{CELULAR} tiene una venta a medio hacer por {TOTAL}.", "3 productos · Marta · desde las 19:52.", "Cancelar la venta")
              + anot("Un aviso por cada celular con una venta empezada. Si la venta se cobra o se cancela desde el celular, el aviso se va solo. Vale igual para un celular dado de baja."),
              SP + btn("Volver", "pri"), 600)
    return PG("Cierre Z · un celular tiene una venta a medio hacer", m, **SIN_TICKET)


def cancelar(_):
    m = modal("Cancelar la venta del celular",
              f'<span style="font-size: 14px">Se borran los {PRODUCTOS} de {CELULAR}. No se puede deshacer.</span>'
              + motivo()
              + anot("Sin motivo elegido, «Cancelar la venta» queda apagado. Queda registrado con quién la canceló, el celular y el total. Al cancelar se vuelve al cierre y el celular avisa «La caja canceló esta venta». Si justo empezó un cobro: «El celular está cobrando esa venta. Esperá a que termine.»"),
              SP + btn("Volver", "sec") + btn("Cancelar la venta", "pri", None, 36, ROJO_LLENO), 460)
    return PG("Cierre Z · cancelar la venta de un celular", m, **SIN_TICKET)


COBRANDO = (f"{CELULAR} está cobrando {TOTAL} con QR.", "Esperá a que termine. Si el celular no está, cancelá el cobro.", "Cancelar el cobro")


def cobrando(_):
    m = modal("Todavía no se puede cerrar",
              aviso("at", *COBRANDO)
              + anot("Con transferencia dice «con transferencia». Se actualiza solo: si el pago entra, el aviso se va; si el cobro vence o se cancela en el celular, pasa a «tiene una venta a medio hacer». «Cancelar el cobro» está siempre: la PC no sabe si el celular se perdió. Abre la ventana que cancela el cobro y la venta juntos. Vale igual para un celular dado de baja."),
              SP + btn("Volver", "pri"), 640)
    return PG("Cierre Z · un celular está cobrando", m, **SIN_TICKET)


def cancelar_cobro(_):
    m = modal("Cancelar el cobro del celular",
              f'<span style="font-size: 14px">Se cancelan el cobro con QR y la venta de {CELULAR}: se borran los {PRODUCTOS}. No se puede deshacer.</span>'
              + motivo()
              + nota("Antes se le pregunta a Mercado Pago si el pago entró.")
              + anot("Un solo paso: sin motivo elegido, «Cancelar el cobro y la venta» queda apagado. Mientras pregunta, el botón dice «Consultando a Mercado Pago…» y no se puede tocar dos veces. Si el pago no entró, se cancelan los dos juntos, queda registrado (quién, el celular, el total y el motivo), el aviso se va y se vuelve al cierre. El celular avisa «La caja canceló esta venta». Con transferencia dice «con transferencia». Lo puede hacer un Cajero, sin PIN."),
              SP + btn("Volver", "sec") + btn("Cancelar el cobro y la venta", "pri", None, 36, ROJO_LLENO), 480)
    return PG("Cierre Z · cancelar el cobro de un celular", m, **SIN_TICKET)


def pago_llego(_):
    m = modal("Cancelar el cobro del celular",
              aviso("ok", "El pago llegó: la venta quedó cobrada.", f"{CELULAR} · {TOTAL} con QR.")
              + anot("No se canceló nada. La venta entra al turno y sale su factura, como cualquier pago digital. El celular, si vuelve, muestra «Venta hecha»."),
              SP + btn("Seguir con el cierre", "pri"), 480)
    return PG("Cierre Z · el pago del celular había llegado", m, **SIN_TICKET)


def sin_respuesta(_):
    m = modal("Cancelar el cobro del celular",
              aviso("err", "Mercado Pago no contesta.", "No sabemos si pagó.")
              + motivo()
              + nota("Si cancelás igual, se cancelan el cobro y la venta. Si el pago entra después, la caja te avisa.")
              + anot("Sin internet dice lo mismo: el cierre se tiene que poder hacer igual. Hasta que se elija, no se cancela nada. El motivo viene elegido de la ventana anterior y se puede cambiar. «Cancelar igual» cancela el cobro y la venta juntos, queda registrado, el aviso se va y se vuelve al cierre."),
              btn("Volver", "sec") + SP + btn("Cancelar igual", "danger") + btn("Probar de nuevo", "pri"), 520)
    return PG("Cierre Z · Mercado Pago no contesta", m, **SIN_TICKET)


def dos(_):
    m = modal("Todavía no se puede cerrar",
              aviso("err", f"{CELULAR} tiene una venta a medio hacer por {TOTAL}.", "3 productos · Marta · desde las 19:52.", "Cancelar la venta")
              + aviso("at", "«Celular de Lucas» está cobrando $8.400,00 con transferencia.", "Esperá a que termine. Si el celular no está, cancelá el cobro.", "Cancelar el cobro")
              + anot("Un aviso por celular, primero las ventas sin cobro en curso. Cada uno se resuelve por separado."),
              SP + btn("Volver", "pri"), 640)
    return PG("Cierre Z · dos celulares a la vez", m, **SIN_TICKET)


LAMINAS = [("Cierre-celular-venta", venta), ("Cierre-celular-cancelar", cancelar), ("Cierre-celular-cobrando", cobrando),
           ("Cierre-celular-cancelar-cobro", cancelar_cobro), ("Cierre-celular-pago-llego", pago_llego), ("Cierre-celular-sin-respuesta", sin_respuesta), ("Cierre-celular-dos", dos)]

if __name__ == "__main__":
    os.makedirs(os.path.join(AQUI, "project"), exist_ok=True)
    for nombre, fn in LAMINAS:
        html = fn(1920).replace("</title>", " · propuesta sin aprobar</title>", 1)
        open(os.path.join(AQUI, "project", f"Z-{nombre}-1920.dc.html"), "w", encoding="utf-8").write(html)
    print(len(LAMINAS), "láminas")
