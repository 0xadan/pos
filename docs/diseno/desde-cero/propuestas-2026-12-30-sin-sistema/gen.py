"""Ventas sin sistema en la PC (T-AND2-04, RF-95, RN-28.1, 28.5 y 28.9, CP-121), a 1920 como las láminas de base.

Aprobadas por delegación del Dueño el 2026-12-30 (docs/tareas/DELEGADO-20261230.md).
Parte de Z-Cierre-Z-1920 y Z-Cierre-X-1920 (src/cierres.py: cerrar y cierre_x) y de I-Facturas-pendientes-1920
(src/informes.py: facturas_c). La tarjeta de «elegir el cobro» no tenía lámina: copia la que ya está programada
(components/pendientes/TarjetaPendiente.svelte y ElegirTransferencia.svelte), que es un aviso ámbar con opciones.

Uso: python3 -B gen.py   (escribe project/*.dc.html)
Usa las piezas del lienzo (../src) sin tocarlas. Ver: make lienzo LIENZO=<esta carpeta> PANTALLAS="…".
"""
import os, sys
AQUI = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.join(AQUI, "..", "src"))
from cierres import PG, modal, aviso, btn, field, nota, icon, SP, ROW, LINE, INK, INK2, RED, NAVY, BORDE, AMB  # noqa: E402
from cierres import sec as sec_c  # noqa: E402
from caja import anot, pin_row  # noqa: E402
import gestion as g  # noqa: E402
from informes import FA  # noqa: E402

SIN_TICKET = dict(estado="vacio", total="$0", centro=f'<div style="height: 100%; display: flex; align-items: center; justify-content: center; color: {INK2}">Sin ticket abierto</div>')

# Los mismos datos de las láminas de base, con centavos como los muestra la app.
MEDIOS = [("Efectivo", "42 ventas", "$312.400,00"), ("Transferencia · MP Local", "11 ventas", "$148.900,00"), ("Transferencia · MP Verdulería", "3 ventas", "$27.500,00"),
          ("QR · MP Local", "9 ventas", "$96.300,00"), ("Tarjeta · Point del mostrador", "6 ventas · lote 042", "$118.750,00"), ("Fiado", "4 ventas", "$31.200,00")]
MOVS = [("Efectivo inicial", "$20.000,00"), ("Ventas en efectivo", "$312.400,00"), ("Ingresos", "$5.000,00"), ("Retiros", "−$15.000,00"),
        ("Pagos a proveedores", "−$48.000,00"), ("Devoluciones en efectivo", "−$6.900,00")]


def dato(l, v, fuerte=False, ultimo=False):
    return (f'<div style="display: flex; align-items: center; gap: 8px; height: 30px; padding: 0 10px; {"" if ultimo else ROW}; {"font-weight: 700" if fuerte else ""}">'
            f'<span style="flex: 1; min-width: 0; white-space: nowrap; overflow: hidden; text-overflow: ellipsis">{l}</span><b>{v}</b></div>')


def caja_datos(*filas):
    return f'<div style="border: 1px solid {LINE}; border-radius: 6px; font-size: 13.5px">{"".join(filas)}</div>'


def kv(rows, bold_last=False):
    return caja_datos(*(dato(l, v, bold_last and i == len(rows) - 1, i == len(rows) - 1) for i, (l, v) in enumerate(rows)))


def tabla_medios():
    r = "".join(f'<div role="row" style="display: flex; align-items: center; gap: 8px; height: 30px; padding: 0 10px; {ROW}"><span style="flex: 1; min-width: 0; white-space: nowrap; overflow: hidden; text-overflow: ellipsis">{m}</span>'
                f'<span style="width: 150px; font-size: 12.5px; color: {INK2}">{d}</span><b style="width: 96px; text-align: right">{t}</b></div>' for m, d, t in MEDIOS)
    return (f'<div role="table" aria-label="Ventas por medio" style="border: 1px solid {LINE}; border-radius: 6px; font-size: 13.5px">{r}'
            f'<div style="display: flex; align-items: center; height: 34px; padding: 0 10px; font-weight: 800"><span style="flex: 1">Total vendido · 75 ventas</span><span style="font-size: 16px">$735.050,00</span></div></div>')


def deudas():
    return sec_c("Deudas cobradas") + kv([("Transferencia · MP Local", "$8.500,00")])


def sin_sistema(ya_contado=None):
    """El renglón aparte (RN-28.1): cuántas, cuánto por medio y, si se pasaron después de un cierre, el efectivo ya contado (28.9)."""
    filas = [dato("Efectivo", "$13.800,00"), dato("Transferencia", "$7.500,00"), dato("3 ventas, ya sumadas arriba", "$21.300,00", True, ya_contado is None)]
    if ya_contado:
        filas.append(dato("Efectivo que ya se contó en el cierre anterior", ya_contado, False, True))
    return sec_c("Ventas sin sistema") + caja_datos(*filas)


def contado(valor, dif_rotulo, dif_valor):
    return (f'<div style="display: flex; gap: 8px"><div style="flex: 1; border: 1px solid {LINE}; border-radius: 6px; padding: 8px 12px"><div style="font-size: 12px; font-weight: 700; color: {INK2}">Contaste</div><div style="font-size: 24px; font-weight: 800">{valor}</div></div>'
            f'<div style="flex: 1; border: 2px solid {RED}; border-radius: 6px; padding: 8px 12px"><div style="display: flex; align-items: center; gap: 4px; font-size: 12px; font-weight: 700; color: {RED}">{icon("alert", 13)}{dif_rotulo}</div><div style="font-size: 24px; font-weight: 800; color: {RED}">{dif_valor}</div></div></div>')


def cierre_z(titulo, izquierda, valor, dif, nota_cierre, nota_diseno):
    pie = (btn("Contar de nuevo", "sec") + btn("Imprimir sin cerrar", "sec", "printer") + SP + nota("Se cierra solo con el botón: Enter no cierra.") + btn("Cerrar el turno", "pri", "lock"))
    m = modal("Cerrar el turno", f'<div style="display: flex; gap: 16px"><div style="flex: 1.25; min-width: 0; display: flex; flex-direction: column; gap: 8px">{sec_c("Ventas por medio y por cuenta")}{tabla_medios()}{izquierda}</div>'
              f'<div style="flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 8px">{sec_c("Efectivo")}{kv(MOVS + [("Debería haber", "$267.500,00")], True)}'
              + contado(valor, *dif) + f'<div style="display: flex">{field("Nota del cierre (opcional)", nota_cierre, fid="nc")}</div>' + anot(nota_diseno) + '</div></div>',
              pie, 960, "Cierre Z · paso 2 de 2 · Ana · desde las 08:02")
    return PG(titulo, m, **SIN_TICKET)


# ---------- 1. Cierre Z: un celular tiene ventas sin pasar y otro no se conectó (RN-28.9, CP-121)
def z_avisos(_):
    izq = (sec_c("Para revisar antes de cerrar")
           + aviso("at", "«Celular de Marta» tiene 3 ventas sin pasar por $21.300,00.", "Pasalas desde ese celular. Si cerrás antes, entran en el turno que sigue.")
           + aviso("at", "«Celular de Lucas» no se conectó desde que volvió el sistema.", "Puede tener ventas guardadas.")
           + aviso("at", "Hay 2 tickets en espera.", "Pasan al turno siguiente.", "Ver los tickets")
           + aviso("at", "Lote 042 del Point: 6 cupones por $118.750,00.", "Cerralo en la terminal."))
    n = ("Los dos primeros son nuevos y no frenan: «Cerrar el turno» sigue prendido. Un aviso por celular, arriba de los demás. No llevan botón: las ventas se pasan desde el celular. "
                  "Se van solos cuando el celular las pasa o se conecta. El segundo sale solo si el sistema estuvo apagado en este turno. Con 1 venta: «tiene 1 venta sin pasar por $4.200,00».")
    return cierre_z("Cierre Z · un celular tiene ventas sin pasar", izq, "$265.500,00", ("Faltan", "$2.000,00"), "Faltó un billete de $2.000, lo reviso mañana", n)


# ---------- 2. Resumen del turno con ventas sin sistema (RN-28.1)
def x_renglon(_):
    m = modal("Cómo va el turno", f'<div style="display: flex; gap: 16px"><div style="flex: 1.3; min-width: 0; display: flex; flex-direction: column; gap: 8px">{sec_c("Ventas por medio y por cuenta")}{tabla_medios()}{sin_sistema()}{deudas()}'
              + anot("«Ventas sin sistema» sale solo si en el turno se pasaron ventas de un celular. Va igual en el paso 2 del Cierre Z. Con 1 venta: «1 venta, ya sumada arriba». Solo los medios con ventas.") + '</div>'
              f'<div style="flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 8px">{sec_c("Movimientos del cajón")}{kv(MOVS)}'
              + nota("Acá no se muestra cuánto efectivo debería haber ni la diferencia: eso sale al contar y cerrar.") + '</div></div>',
              btn("Imprimir", "sec", "printer") + SP + btn("Cerrar", "pri"), 900, "Cierre X · Ana · desde las 08:02")
    return PG("Cierre X · con ventas sin sistema", m)


# ---------- 2b. Cierre Z del turno siguiente: el efectivo de esas ventas ya se había contado (RN-28.9)
def z_ya_contado(_):
    izq = (sin_sistema("$13.800,00") + deudas() + sec_c("Para revisar antes de cerrar") + aviso("at", "Hay 2 tickets en espera.", "Pasan al turno siguiente.", "Ver los tickets"))
    n = ("El último renglón sale solo si las ventas se pasaron después de un Cierre Z. Esa plata no está en el cajón: se contó en el cierre anterior, y por eso acá falta. No cambia «Debería haber».")
    return cierre_z("Cierre Z · ventas sin sistema ya contadas", izq, "$253.700,00", ("Faltan", "$13.800,00"), "Los $13.800 son de las ventas del celular de ayer", n)


# ---------- 3. Facturas: elegir el cobro de una venta sin sistema (RN-28.5)
def opcion(linea, detalle="", on=False):
    d = f"border: 5px solid {NAVY}" if on else f"border: 1.5px solid {BORDE}; background: #fff"
    s = f'<span style="display: block; font-size: 12.5px; color: {INK2}">{detalle}</span>' if detalle else ""
    return (f'<label style="display: flex; align-items: center; gap: 12px; min-height: 36px; font-size: 13.5px"><span style="flex: none; width: 16px; height: 16px; border-radius: 50%; box-sizing: border-box; {d}"></span>'
            f'<span style="min-width: 0; padding: 4px 0">{linea}{s}</span></label>')


def tarjeta(titulo, frase, datos, opciones, boton, pin=""):
    """La tarjeta de pendientes ya programada: aviso ámbar con ícono, título, frase, datos y las opciones debajo."""
    return (f'<li style="list-style: none; display: flex; flex-direction: column; border: 1px solid #E8CF9B; background: #FFF6E5; border-radius: 6px; padding: 8px 10px; font-size: 13.5px">'
            f'<div style="display: flex; align-items: center; gap: 10px"><span style="color: {AMB}; display: flex">{icon("alert", 18)}</span>'
            f'<div style="flex: 1; min-width: 0"><p style="margin: 0; font-weight: 700">{titulo}</p><p style="margin: 0; color: {INK2}">{frase}</p><p style="margin: 0; font-size: 12.5px; color: {INK2}">{datos}</p></div>{boton}</div>'
            f'<div role="radiogroup" aria-label="{titulo}" style="margin-top: 4px; padding-left: 28px; display: flex; flex-direction: column; gap: 4px">{opciones}{pin}</div></li>')


APAGADO = "opacity: .45"


def elegir(_):
    con = tarjeta("Ticket 1.302, vendido sin sistema: ¿cuál es su cobro?", "Su factura va a ser la del cobro que elijas.", "Cobrado hoy 11:42 · $7.500,00 en MP Local",
                  opcion("<b>hoy 11:44</b> · Transferencia de Juan P. · <b>$7.500,00</b>", "Todavía sin factura · Operación 98123456701", True)
                  + opcion("<b>hoy 12:03</b> · Transferencia de Rosa M. · <b>$7.500,00</b>", "Ya facturada · Operación 98123460218")
                  + opcion("Ninguno de estos: se factura aparte"),
                  btn("Confirmar", "pri", None, 30), pin_row("Elegir a qué cobro corresponde pide el PIN del Dueño y queda registrado."))
    sin = tarjeta("Ticket 1.305, vendido sin sistema: no apareció su cobro", "Queda sin factura. Si el cobro llega, aparece acá para elegirlo.", "Cobrado hoy 12:10 · $4.200,00 en MP Verdulería",
                  opcion("Facturarla igual: la plata entró y no figura entre los cobros"),
                  btn("Confirmar", "pri", None, 30, APAGADO))
    t = g.tabla([("Comprobante", 140, "l"), ("Por qué se hizo", None, "l"), ("Negocio", 210, "l"), ("Importe", 100, "r"), ("Qué pasa", 310, "l"), ("", 170, "r")],
                [[f"<b>{c}</b>", o, n, m if "," in m else m + ",00", g.estado(e, k), btn(a, "sec", None, 30)] for c, o, n, m, e, k, a in FA], None, 44, "Facturas pendientes")
    notas = anot("Las dos tarjetas son las de «¿cuál es su cobro?» que ya existen, con otro texto cuando la venta se hizo sin sistema. Van arriba, en las dos pestañas. "
                 "«Confirmar» se prende al marcar una opción; el PIN aparece en la tarjeta donde se marcó. Operando un Cajero las opciones quedan apagadas y dice «Elegir cuál es lo hace el Dueño.» "
                 "No hay botón para dejarla sin factura: es no tocar la tarjeta, que sigue ahí. "
                 "Al confirmar: «Listo. Quedó anotado qué cobro es.» o «Listo. Esta venta se factura aparte.» Con una fila elegida, su ficha va debajo como en la lámina aprobada.")
    cuerpo = g.panel(f'<ul style="margin: 0; padding: 0; display: flex; flex-direction: column; gap: 10px">{con}{sin}</ul>'
                     + aviso("at", "Hay 4 comprobantes sin salir.", "El más viejo es del 12/12.") + t + notas, title="Comprobantes sin terminar")
    return g.G("Elegir el cobro de una venta sin sistema", "Facturas", "Facturas", g.tabs(["Pendientes · 6", "Ventas sin factura · 4"], 0, btn("Actualizar", "sec", None, 34)), cuerpo, col=True)


LAMINAS = [("Z-Cierre-Z-celulares-sin-pasar", z_avisos), ("Z-Cierre-X-ventas-sin-sistema", x_renglon), ("Z-Cierre-Z-sin-sistema-ya-contado", z_ya_contado), ("I-Facturas-elegir-cobro-sin-sistema", elegir)]

if __name__ == "__main__":
    os.makedirs(os.path.join(AQUI, "project"), exist_ok=True)
    for nombre, fn in LAMINAS:
        html = fn(1920).replace("</title>", " · propuesta 2026-12-30, sin aprobar</title>", 1)
        open(os.path.join(AQUI, "project", f"{nombre}-1920.dc.html"), "w", encoding="utf-8").write(html)
    print(len(LAMINAS), "láminas")
