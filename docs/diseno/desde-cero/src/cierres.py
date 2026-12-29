"""Tanda 3c · Cierres y movimientos de caja. 1920×1080 (1536×864 al 125 %)."""
from common import *
from a import NAVY, NAVY2, BG, SURF, LINE, INK, INK2, YEL, RED, GREEN, btn, field
from sistema import aviso, AMB, BORDE, SEL, INFO
from caja import caja_body, NUEVO, ROW, SP, radio, pin_row, err, nota, big, seg, modal, quick_row, ibtn

W, H, Z = 1536, 864, 1.25


def PG(title, m, **kw):
    kw.setdefault("modo", "Ventana"); kw.setdefault("aviso_html", None)
    body = (f'<div style="flex: 1; min-width: 0; display: flex; position: relative">{caja_body(W, **kw)}'
            f'<div style="position: absolute; inset: 0; background: rgba(20, 32, 46, .55); display: flex; align-items: center; justify-content: center">{m}</div></div>')
    return page(f"Cierres · {title} · 1920", W, body, BG, INK, h=H, zoom=Z)


def sec(t):
    return f'<h2 style="margin: 0; height: 24px; flex: none; border-bottom: 1px solid {LINE}; color: {NAVY}; font-size: 12.5px; font-weight: 700; display: flex; align-items: center">{t}</h2>'


def kv(rows, bold_last=False):
    out = ""
    for i, r in enumerate(rows):
        l, v = r[0], r[1]
        col = r[2] if len(r) > 2 else ""
        last = i == len(rows) - 1
        out += f'<div style="display: flex; align-items: center; gap: 8px; height: 30px; padding: 0 10px; {"" if last else ROW}; {"font-weight: 700" if (last and bold_last) else ""}"><span style="flex: 1; min-width: 0; white-space: nowrap; overflow: hidden; text-overflow: ellipsis">{l}</span><b style="{("color: " + col) if col else ""}">{v}</b></div>'
    return f'<div style="border: 1px solid {LINE}; border-radius: 6px; font-size: 13.5px">{out}</div>'


VACIA = dict(estado="sin_turno", total="$0", centro=f'<div style="height: 100%; display: flex; align-items: center; justify-content: center; color: {INK2}">La caja está cerrada</div>')


def abrir(_):
    m = modal("Abrir turno", f'<span style="font-size: 14.5px; font-weight: 600">¿Con cuánto efectivo arranca el cajón?</span>'
              + f'<div style="display: flex">{field("Efectivo inicial", "20.000", suffix="$", fid="ini")}</div>' + quick_row(["$10.000", "$20.000", "$30.000"])
              + kv([("Último cierre", "ayer 20:14 · Ana"), ("Quedó en el cajón", "$20.000"), ("Diferencia de ese cierre", "Sin diferencia")])
              + aviso("info", "Hay 1 nota del turno anterior.", "«Pedir cambio al banco»", "Ver la nota")
              + nota("Si ya hay un turno abierto: «La caja ya está abierta desde las 08:02.»"),
              SP + btn("Volver", "sec") + btn("Abrir turno", "pri", "check"), 460, "Ana · Cajero")
    return PG("Abrir turno", m, **VACIA)


def mov(tipo):
    ret = tipo == "Retiro"
    ops = ["Pago de un servicio", "Cambio", "Otro"] if ret else ["Cambio", "Aporte del Dueño", "Otro"]
    cuerpo = (f'<div style="display: flex">{field("Importe", "15.000" if ret else "5.000", suffix="$", fid="imp")}</div>'
              + f'<div><div style="font-size: 12px; font-weight: 600; color: {INK2}">Motivo{" (opcional: no viene ninguno marcado)" if ret else " (obligatorio)"}</div>' + "".join(radio(o, (not ret) and i == 2) for i, o in enumerate(ops)) + '</div>'
              + (f'<div style="display: flex">{field("Detalle (opcional)", "Luz de noviembre", fid="det")}</div>' if ret else
                 f'<label style="display: flex; flex-direction: column; gap: 3px"><span style="font-size: 12px; font-weight: 600; color: {INK2}">¿Cuál?</span><span style="height: 34px; border: 2px solid {RED}; border-radius: 6px; display: flex; align-items: center; padding: 0 9px"><input value="" style="border: 0; outline: 0; width: 100%"></span>{err("Escribí el motivo del ingreso.")}</label>')
              + kv([("Efectivo en el cajón ahora", "$84.250"), ("Queda después", "$69.250" if ret else "$89.250")], True)
              + nota("Abre el cajón e imprime un comprobante interno. Queda registrado con tu usuario."))
    return modal(f"{tipo} de efectivo", cuerpo, SP + btn("Volver", "sec") + btn(f"Registrar el {tipo.lower()}", "pri", "check"), 440)


def retiro(_): return PG("Retiro", mov("Retiro"))
def ingreso(_): return PG("Ingreso", mov("Ingreso"))


def proveedor(_):
    def ag(t, d, on=False):
        dot = f"border: 5px solid {NAVY}" if on else f"border: 1.5px solid {BORDE}"
        return f'<label style="display: flex; align-items: center; gap: 10px; height: 40px; padding: 0 10px; {ROW}; {"background: " + SEL if on else ""}"><span style="flex: none; width: 16px; height: 16px; border-radius: 50%; {dot}"></span><span style="flex: 1"><b>{t}</b> <span style="font-size: 12.5px; color: {INK2}">{d}</span></span></label>'
    m = modal("Pago a proveedor", f'<div style="display: flex; gap: 10px; align-items: flex-end">{field("Proveedor", "Distribuidora Sur", fid="pv", flex="2")}{btn("Proveedor nuevo", "sec", "plus", 34)}</div>'
              + f'<div style="display: flex; gap: 10px">{field("Importe", "48.000", suffix="$", fid="pi")}{field("N.º de factura o remito (opcional)", "0002-00018764", fid="pf", flex="1.4")}</div>'
              + f'<div><div style="font-size: 12px; font-weight: 600; color: {INK2}; margin-bottom: 4px">¿Es por uno de estos pagos pendientes? <span style="font-weight: 400">· lo ve solo el Dueño</span></div><div style="border: 1px solid {LINE}; border-radius: 6px">'
              + ag("$48.000 · vence mañana", "Compra del 15/12", True) + ag("$22.300 · vence el 30/12", "Compra del 19/12") + ag("No, es otro pago", "") + '</div></div>'
              + kv([("Efectivo en el cajón ahora", "$84.250"), ("Queda después", "$36.250")], True)
              + nota("Abre el cajón. Si el pago queda registrado pero no se pudo marcar en la agenda, avisa y no se repite: «El pago se registró, pero no se pudo marcar en la agenda. Marcalo desde Compras.»"),
              SP + btn("Volver", "sec") + btn("Registrar el pago", "pri", "check"), 560)
    return PG("Pago a proveedor", m)


MEDIOS_T = [("Efectivo", "42 ventas", "$312.400"), ("Transferencia · MP Local", "11 ventas", "$148.900"), ("Transferencia · MP Verdulería", "3 ventas", "$27.500"), ("QR · MP Local", "9 ventas", "$96.300"), ("Tarjeta · Point del mostrador", "6 ventas · lote 042", "$118.750"), ("Fiado", "4 ventas", "$31.200")]
MOVS = [("Efectivo inicial", "$20.000"), ("Ventas en efectivo", "$312.400"), ("Ingresos", "$5.000"), ("Retiros", "−$15.000"), ("Pagos a proveedores", "−$48.000"), ("Devoluciones en efectivo", "−$6.900")]


def tabla_medios():
    r = "".join(f'<div role="row" style="display: flex; align-items: center; gap: 8px; height: 30px; padding: 0 10px; {ROW}"><span style="flex: 1; min-width: 0; white-space: nowrap; overflow: hidden; text-overflow: ellipsis">{m}</span><span style="width: 150px; font-size: 12.5px; color: {INK2}">{d}</span><b style="width: 90px; text-align: right">{t}</b></div>' for m, d, t in MEDIOS_T)
    return f'<div role="table" aria-label="Ventas por medio" style="border: 1px solid {LINE}; border-radius: 6px; font-size: 13.5px">{r}<div style="display: flex; align-items: center; height: 34px; padding: 0 10px; font-weight: 800"><span style="flex: 1">Total vendido · 75 ventas</span><span style="font-size: 16px">$735.050</span></div></div>'


def deudas():
    """Solo si en el turno se cobró una deuda sin efectivo (decisión del Dueño, 2026-12-28). No suma al total vendido."""
    return sec("Deudas cobradas") + kv([("Transferencia · MP Local", "$8.500")])


def cierre_x(_):
    m = modal("Cómo va el turno", f'<div style="display: flex; gap: 16px"><div style="flex: 1.3; min-width: 0; display: flex; flex-direction: column; gap: 8px">{sec("Ventas por medio y por cuenta")}{tabla_medios()}{deudas()}</div>'
              f'<div style="flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 8px">{sec("Movimientos del cajón")}{kv(MOVS)}'
              + nota("Acá no se muestra cuánto efectivo debería haber ni la diferencia: eso sale al contar y cerrar.") + '</div></div>',
              btn("Imprimir", "sec", "printer") + SP + btn("Cerrar", "pri"), 900, "Cierre X · Ana · desde las 08:02")
    return PG("Cierre X", m)


BILL = [("$20.000", "6", "$120.000"), ("$10.000", "9", "$90.000"), ("$2.000", "14", "$28.000"), ("$1.000", "21", "$21.000"), ("$500", "8", "$4.000"), ("$200", "5", "$1.000"), ("$100", "12", "$1.200")]


def conteo():
    r = "".join(f'<div style="display: flex; align-items: center; gap: 10px; height: 38px; padding: 0 10px; {ROW}"><b style="width: 80px; text-align: right">{d}</b><span style="color: {INK2}">×</span>'
                f'<span style="width: 84px; height: 30px; border: {"2px solid " + NAVY if i == 3 else "1px solid " + BORDE}; border-radius: 6px; display: flex; align-items: center; padding: 0 9px"><input aria-label="Cantidad de billetes de {d}" value="{n}" style="border: 0; outline: 0; width: 100%; font-weight: 600; text-align: right"></span>{SP}<b>{t}</b></div>' for i, (d, n, t) in enumerate(BILL))
    r += f'<div style="display: flex; align-items: center; gap: 10px; height: 38px; padding: 0 10px"><b style="width: 80px; text-align: right">Monedas</b><span style="color: {INK2}">$</span><span style="width: 84px; height: 30px; border: 1px solid {BORDE}; border-radius: 6px; display: flex; align-items: center; padding: 0 9px"><input aria-label="Monedas" value="300" style="border: 0; outline: 0; width: 100%; font-weight: 600; text-align: right"></span>{SP}<b>$300</b></div>'
    return f'<div style="border: 1px solid {LINE}; border-radius: 6px; font-size: 13.5px">{r}</div>'


def contar(_):
    m = modal("Contar el efectivo", f'<div style="display: flex; gap: 16px"><div style="flex: 1.2; min-width: 0">{conteo()}</div><div style="flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 10px"><div style="border: 1px solid {LINE}; border-radius: 6px; padding: 8px 12px"><div style="font-size: 12px; font-weight: 700; color: {INK2}">Contaste</div><div style="font-size: 30px; font-weight: 900; letter-spacing: -0.03em; line-height: 1.1">$265.500</div></div>'
              + aviso("info", "Primero se cuenta, después se compara.", "El sistema no muestra cuánto debería haber hasta que declarás.") + nota("Después de declarar aparece el resultado: «Sin diferencia», «Faltan $2.000» o «Sobran $500», y se puede contar de nuevo.")
              + nota("Declarar no cierra el turno: deja anotado el conteo y se sigue vendiendo.") + f'<div style="display: flex; align-items: center; gap: 6px; font-size: 12.5px">{NUEVO}<span style="color: {INK2}">Guardar el detalle billete por billete (hoy se guarda solo el total).</span></div></div></div>',
              nota("Tab pasa de un billete al otro.") + SP + btn("Volver", "sec") + btn("Declarar $265.500", "pri", "check"), 760)
    return PG("Contar el efectivo", m)


def cerrar(_):
    m = modal("Cerrar el turno", f'<div style="display: flex; gap: 16px"><div style="flex: 1.25; min-width: 0; display: flex; flex-direction: column; gap: 8px">{sec("Ventas por medio y por cuenta")}{tabla_medios()}{deudas()}{sec("Para revisar antes de cerrar")}'
              + aviso("at", "Hay 2 tickets en espera.", "Pasan al turno siguiente.", "Ver los tickets") + aviso("at", "Lote 042 del Point: 6 cupones por $118.750.", "Cerralo en la terminal.") + aviso("at", "La copia del 19/12 no se subió y el certificado de Verdulería vence en 12 días.", "El disco y las facturas están bien.", "Ver los avisos") + '</div>'
              f'<div style="flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 8px">{sec("Efectivo")}{kv(MOVS + [("Debería haber", "$267.500")], True)}'
              f'<div style="display: flex; gap: 8px"><div style="flex: 1; border: 1px solid {LINE}; border-radius: 6px; padding: 8px 12px"><div style="font-size: 12px; font-weight: 700; color: {INK2}">Contaste</div><div style="font-size: 24px; font-weight: 800">$265.500</div></div>'
              f'<div style="flex: 1; border: 2px solid {RED}; border-radius: 6px; padding: 8px 12px"><div style="display: flex; align-items: center; gap: 4px; font-size: 12px; font-weight: 700; color: {RED}">{icon("alert", 13)}Faltan</div><div style="font-size: 24px; font-weight: 800; color: {RED}">$2.000</div></div></div>'
              + f'<div style="display: flex">{field("Nota del cierre (opcional)", "Faltó un billete de $2.000, lo reviso mañana", fid="nc")}</div>' + '</div></div>',
              btn("Contar de nuevo", "sec") + btn("Imprimir sin cerrar", "sec", "printer") + SP + nota("Se cierra solo con el botón: Enter no cierra.") + btn("Cerrar el turno", "pri", "lock"), 960, "Cierre Z · paso 2 de 2 · Ana · desde las 08:02")
    return PG("Cierre Z", m, estado="vacio", total="$0", centro=f'<div style="height: 100%; display: flex; align-items: center; justify-content: center; color: {INK2}">Sin ticket abierto</div>')


def cerrado(_):
    m = modal("Turno cerrado", f'<div style="display: flex; flex-direction: column; align-items: center; gap: 6px; text-align: center; padding: 6px 0"><span style="color: {GREEN}">{icon("check", 36, sw=2.2)}</span><b style="font-size: 20px">El turno quedó cerrado a las 20:14</b><span style="font-size: 13.5px; color: {INK2}">Vendiste $735.050 en 75 ventas · faltaron $2.000 en el efectivo</span></div>'
              + aviso("ok", "El cierre se imprimió.", "") + aviso("ok", "La copia de seguridad se guardó en esta PC.", "Se está subiendo a Google Drive.")
              + nota("Si la copia falla no bloquea el cierre: «No se pudo hacer la copia. Probá de nuevo desde Configuración.» Sin contraseña cargada: «Falta la contraseña de las copias: cargala en Configuración.»"),
              btn("Reimprimir", "sec", "printer") + btn("Mandar el resumen al Dueño por WhatsApp", "sec") + SP + btn("Listo", "pri"), 560)
    return PG("Turno cerrado", m, **VACIA)


def bloqueado(_):
    m = modal("Todavía no se puede cerrar", aviso("err", "Hay un ticket abierto con 8 productos.", "Cobralo, mandalo a espera o cancelalo.", "Ir al ticket")
              + aviso("at", "El efectivo cambió mientras contabas.", "Entró una venta de $4.650. Contá de nuevo para comparar bien.", "Contar de nuevo")
              + nota("Son dos casos distintos; se muestra el que corresponda."), SP + btn("Volver", "pri"), 560)
    return PG("Cierre bloqueado", m)


def anteriores(_):
    cs = (("Hoy", "08:02", "20:14", "Ana", "$735.050", "Faltaron $2.000", RED), ("Ayer", "08:05", "20:10", "Ana", "$688.300", "Sin diferencia", INK2), ("20/12", "08:00", "20:31", "Lucía", "$702.900", "Sobraron $500", AMB), ("19/12", "08:03", "20:08", "Ana", "$655.120", "Sin diferencia", INK2), ("18/12", "08:01", "20:02", "Ana", "$611.480", "Sin diferencia", INK2))
    r = "".join(f'<div role="row" style="display: flex; align-items: center; gap: 10px; height: 40px; padding: 0 12px; {ROW}; {"background: " + SEL + "; box-shadow: inset 4px 0 0 " + NAVY + "; font-weight: 700" if i == 0 else ""}"><span style="width: 56px">{d}</span><span style="width: 110px; color: {INK2}; font-weight: 400">{a} a {c}</span><span style="width: 60px; font-weight: 400">{q}</span><b style="width: 90px; text-align: right">{v}</b><span style="flex: 1; color: {col}; font-weight: 600; font-size: 13px">{df}</span>{btn("Reimprimir", "sec", "printer", 30)}{btn("Mandar resumen", "sec", None, 30)}</div>' for i, (d, a, c, q, v, df, col) in enumerate(cs))
    m = modal("Cierres anteriores", f'<div role="table" aria-label="Cierres" style="border: 1px solid {LINE}; border-radius: 6px; overflow: hidden; font-size: 13.5px"><div role="row" style="display: flex; gap: 10px; height: 26px; align-items: center; padding: 0 12px; background: {NAVY}; color: #fff; font-size: 11.5px; font-weight: 700"><span style="width: 56px">Día</span><span style="width: 110px">Horario</span><span style="width: 60px">Quién</span><span style="width: 90px; text-align: right">Vendido</span><span style="flex: 1">Efectivo</span></div>{r}</div>'
              + nota("Los últimos 10. «Enviar resumen» lo copia o lo abre en WhatsApp. Vacío: «Todavía no hay cierres.»"), SP + btn("Cerrar", "pri"), 800)
    return PG("Cierres anteriores", m)


def resumen(_):
    txt = "El Molino · martes 22/12\\nVendido: $735.050 en 75 ventas\\nEfectivo $312.400 · Transferencia $176.400\\nQR $96.300 · Tarjeta $118.750 · Fiado $31.200\\nEfectivo: faltaron $2.000\\nTope anual: El Molino 62 % · Verdulería 31 %\\nCopia de seguridad: hecha".replace("\\n", "<br>")
    m = modal("Resumen del día", f'<div style="display: flex; gap: 16px"><div style="flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 8px">{sec("Así sale el mensaje")}<div style="border: 1px solid {LINE}; border-radius: 6px; background: {BG}; padding: 12px 14px; font-size: 13.5px; line-height: 1.6">{txt}</div></div>'
              f'<div style="flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 8px">{sec("Tope anual por negocio")}{kv([("El Molino · CUIT 27-18456789-3", "62 %"), ("Verdulería · CUIT 20-30111222-7", "31 %")])}{sec("Copia de seguridad")}{aviso("ok", "Hecha a las 20:14.", "Subida a Google Drive.")}'
              + nota("Lo ve solo el Dueño. Mientras se arma: «Armando el resumen…». Si falla: «No se pudo armar el resumen. Probá de nuevo.»") + '</div></div>',
              SP + btn("Copiar", "sec") + btn("Abrir WhatsApp", "pri"), 820, "Solo el Dueño")
    return PG("Resumen del día", m, **VACIA)


def salud(_):
    def it(kind, t, d, a):
        return aviso(kind, t, d, a)
    m = modal("Cómo está el sistema", sec("Hay que resolver") + it("err", "1 factura rechazada por ARCA.", "Venta 1.281 · $15.300.", "Ir a Facturas") + it("err", "La impresora no responde.", "Revisá el cable y que esté prendida.", "Probar")
              + sec("Para tener en cuenta") + it("at", "El Molino va por el 92 % del tope anual.", "Conviene cobrar con otra cuenta.", "Ver el tope") + it("at", "Hace 3 días que no se sube la copia a Google Drive.", "", "Ir a Copias") + it("at", "El certificado de ARCA vence en 12 días.", "", "Ver el certificado") + it("at", "El disco está casi lleno: queda el 9 %.", "Avisá a quien te instaló el sistema.", None)
              + nota("Se abre desde el menú «Caja y turno» y desde el aviso del encabezado. Sin nada pendiente: «Todo en orden.»"), SP + btn("Cerrar", "pri"), 640)
    return PG("Avisos de salud", m)


GRUPOS = [
    ("Abrir y mover plata", [("Abrir-turno", abrir), ("Retiro", retiro), ("Ingreso", ingreso), ("Pago-a-proveedor", proveedor)]),
    ("Contar y cerrar", [("Cierre-X", cierre_x), ("Contar", contar), ("Cierre-Z", cerrar), ("Cierre-bloqueado", bloqueado), ("Turno-cerrado", cerrado)]),
    ("Después del cierre", [("Cierres-anteriores", anteriores), ("Resumen-del-dia", resumen), ("Salud", salud)]),
]
