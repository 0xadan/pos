"""Tanda 3b · Cobro. Tamaño principal 1920×1080 (1536×864 al 125 %); control en 1024×768.

Reglas de esta zona (crítica del 22/12):
- Con una sola parte la ventana es angosta y no muestra «Partes del pago». La columna aparece con dos o más.
- Un solo amarillo por pantalla: lo que se cobra ahora. El total del ticket, cuando es otro número, va en blanco.
- La cuenta que cobra viene elegida (la sugerida); la cajera no ve el tope. «Cambiar la cuenta» abre un paso.
- Los pasos extra (cuenta, datos del cliente, rubro) reemplazan el cuerpo de la ventana: nunca ventana sobre ventana.
"""
from common import *
from a import NAVY, NAVY2, BG, SURF, LINE, INK, INK2, YEL, RED, GREEN, btn, field
from sistema import aviso, AMB, BORDE, SEL, INFO
from caja import caja_body, NUEVO, ROW, SP, kbd, radio, pin_row, err, nota, big, seg, modal, ibtn

MEDIOS = (("Efectivo", "cash"), ("Transferencia", "transfer"), ("QR", "qr"), ("Tarjeta", "card"), ("Fiado", "book"))
IC = dict(MEDIOS)
LAB = f"font-size: 12px; font-weight: 600; color: {INK2}; margin-bottom: 4px"
A_MANO = "Ya pagó: cargar a mano"
CANCELAR = "Cancelar el cobro"


def dims(size):
    return (1536, 864, 1.25) if size == 1920 else (size, 768, 1)


def wide_of(size): return dims(size)[0] >= 1300


def PG(title, size, body):
    w, h, z = dims(size)
    return page(f"Cobro · {title} · {size}", w, body, BG, INK, h=h, zoom=z)


def tecla(k, on):
    """Insignia de tecla: solo se ve con Alt apretado."""
    return f'<span style="margin-left: 6px; display: inline-flex">{kbd(k)}</span>' if on else ""


# ------------------------------------------------------------------ piezas
def ficha(kind, t):
    """F33: una sola forma de decir cómo va el cobro. falta = ámbar con triángulo; espera = reloj; ok = verde."""
    c, ic = {"ok": (GREEN, "check"), "falta": (AMB, "alert"), "espera": (NAVY, "pause"), "err": (RED, "alert")}[kind]
    return f'<span style="display: inline-flex; align-items: center; gap: 5px; color: {c}; font-weight: 700; font-size: 13px; white-space: nowrap">{icon(ic, 15)}{t}</span>'


def acobrar(lab, monto, det="", wide=True):
    """El único amarillo de la pantalla: lo que se cobra ahora."""
    d = f'<span style="font-size: 12.5px; font-weight: 600; text-align: right; line-height: 1.35">{det}</span>' if det and wide else ""
    return (f'<div style="flex: none; background: {YEL}; color: {NAVY2}; border-radius: 8px; padding: 8px 16px; display: flex; align-items: center; gap: 12px">'
            f'<span style="font-size: 13.5px; font-weight: 700; white-space: nowrap">{lab}</span>{SP}{d}<span style="font-size: {40 if wide else 26}px; font-weight: 900; letter-spacing: -0.03em; line-height: 1.1; white-space: nowrap">{monto}</span></div>')


def blanco(lab, monto, size=40, color=INK):
    """Número grande que no es lo que se cobra (vuelto, queda en la cuenta): tarjeta blanca."""
    return (f'<div style="flex: none; background: #fff; border: 2px solid {NAVY}; border-radius: 8px; padding: 8px 16px; display: flex; align-items: center; gap: 12px">'
            f'<span style="font-size: 13.5px; font-weight: 700">{lab}</span>{SP}<span style="font-size: {size}px; font-weight: 900; letter-spacing: -0.03em; line-height: 1.1; color: {color}">{monto}</span></div>')


def medios(sel, wide, off=(), alt=False):
    out = ""
    for i, (n, ic) in enumerate(MEDIOS):
        on, dis = n == sel, n in off
        st = f"background: {NAVY}; color: #fff; border-color: {NAVY}" if on else (f"background: {BG}; color: {INK2}; border-color: {BORDE}; border-style: dashed" if dis else f"background: #fff; color: {INK}; border-color: {BORDE}")
        i_ = icon("wifi", 15) if dis else (icon(ic, 15) if wide else "")
        out += (f'<button type="button" aria-pressed="{"true" if on else "false"}"{" aria-disabled=true" if dis else ""} style="flex: 1 1 auto; height: 38px; padding: 0 8px; border: 1px solid; margin-left: -1px; font-weight: 600; font-size: {13.5 if wide else 12.5}px; '
                f'display: flex; align-items: center; justify-content: center; gap: 6px; white-space: nowrap; {st}">{i_}{n}{" · sin internet" if dis and wide else ""}{tecla(str(i + 1), alt)}</button>')
    return f'<div role="group" aria-label="Medio de pago" style="flex: none; display: flex; padding-left: 1px">{out}</div>'


def cobra(nombre="Mercado Pago · Local", det="elmolino.mp · factura El Molino", lab="Cuenta que cobra", cambiar="Cambiar la cuenta", marca=True):
    """Decisión 3: la cuenta sugerida ya viene puesta. Sin porcentajes del tope."""
    m = f'<span style="border: 1px solid {NAVY}; color: {NAVY}; border-radius: 4px; padding: 0 6px; font-size: 12px; font-weight: 700">Sugerida</span>' if marca else ""
    return (f'<div style="flex: none"><div style="{LAB}">{lab}</div><div style="display: flex; align-items: center; gap: 10px; border: 1px solid {LINE}; border-radius: 6px; height: 46px; padding: 0 8px 0 12px; background: #fff">'
            f'<span style="flex: 1; min-width: 0; white-space: nowrap; overflow: hidden; text-overflow: ellipsis"><b>{nombre}</b> <span style="font-size: 12.5px; color: {INK2}">· {det}</span></span>{m}{btn(cambiar, "sec", None, 30)}</div></div>')


def fac(kind, t):
    c, ic = {"ok": (GREEN, "check"), "no": (INK2, "info"), "at": (AMB, "alert")}[kind]
    return f'<div style="flex: none; display: flex; gap: 8px; align-items: flex-start; font-size: 13px"><span style="color: {c}; display: flex">{icon(ic, 17)}</span><span>{t}</span></div>'


def casilla(t, on=False):
    b = (f'<span style="flex: none; width: 16px; height: 16px; border-radius: 3px; background: {NAVY}; display: flex; align-items: center; justify-content: center">{icon("check", 12, "#fff", 3)}</span>' if on
         else f'<span style="flex: none; width: 16px; height: 16px; border-radius: 3px; border: 1.5px solid {BORDE}; background: #fff"></span>')
    return f'<label style="display: flex; align-items: center; gap: 8px; font-size: 13.5px; white-space: nowrap">{b}{t}</label>'


def principal(t, off=False, w=None, alt=False, k="Enter"):
    ws = f"width: {w}px; flex: none" if w else "flex: none"
    return (f'<button type="button"{" aria-disabled=true" if off else ""} style="{ws}; height: 48px; padding: 0 22px; border-radius: 8px; border: 0; background: {NAVY}; color: #fff; font-size: 16px; font-weight: 800; '
            f'white-space: nowrap; display: flex; align-items: center; justify-content: center; {"opacity: .45" if off else ""}">{t}{tecla(k, alt)}</button>')


def cabecera(sub, lector=True, x=True):
    lec = f'<span style="display: flex; align-items: center; gap: 6px; font-size: 12.5px; color: #D7E0EE; white-space: nowrap">{icon("barcode", 15)}El lector espera hasta terminar el cobro</span>' if lector else ""
    cer = (f'<button type="button" aria-label="Volver al ticket" style="width: 36px; height: 36px; border: 0; border-radius: 6px; background: transparent; color: #fff; display: flex; align-items: center; justify-content: center">{icon("x", 18)}</button>' if x else '<span style="width: 10px"></span>')
    return (f'<div style="flex: none; height: 50px; background: {NAVY}; color: #fff; display: flex; align-items: center; padding: 0 8px 0 18px; gap: 12px">'
            f'<h1 style="margin: 0; font-size: 18px; font-weight: 800; white-space: nowrap">Cobrar el ticket</h1><span style="font-size: 12.5px; color: #D7E0EE; white-space: nowrap">{sub}</span><span style="flex: 1"></span>{lec}{cer}</div>')


def sobre_caja(size, dlg):
    w, h, z = dims(size)
    return (f'<div style="flex: 1; min-width: 0; display: flex; position: relative">{caja_body(w, modo="Ventana", aviso_html=None)}'
            f'<div style="position: absolute; inset: 0; background: rgba(20, 32, 46, .6); display: flex; align-items: center; justify-content: center">{dlg}</div></div>')


# ------------------------------------------------------------------ una sola parte: ventana angosta
def simple(size, centro, boton, sub="", boton_off=False, estado=None, imprimir=True, volver="Volver al ticket", x=True, lector=True, alt=False, ancho=780, pie_izq=None, ancho_boton=250):
    """Sin columna de partes ni «Parte 1». El botón principal va al pie del formulario."""
    est = ficha(*estado) if estado else ""
    izq = pie_izq if pie_izq is not None else (casilla("Imprimir el ticket" + tecla("P", alt)) if imprimir else "")
    pie = (f'<div style="flex: none; display: flex; align-items: center; gap: 12px; padding: 10px 16px; border-top: 1px solid {LINE}; background: {BG}">{izq}{est}{SP}'
           f'{btn(volver + tecla("Esc", alt), "sec", None, 48) if volver else ""}{principal(boton, boton_off, ancho_boton, alt) if boton else ""}</div>')
    dlg = (f'<div role="dialog" aria-label="Cobrar" style="width: {ancho}px; background: #fff; border-radius: 10px; overflow: hidden; display: flex; flex-direction: column; border: 1px solid {NAVY2}">'
           f'{cabecera(sub, lector, x)}<div style="display: flex; flex-direction: column; gap: 12px; padding: 14px 16px">{centro}</div>{pie}</div>')
    return sobre_caja(size, dlg)


# ------------------------------------------------------------------ dos o más partes: aparece la columna
def parte(n, name, monto, estado):
    on = estado == "on"
    st = f"background: {NAVY}; color: #fff; border: 1px solid {NAVY}" if on else f"background: #fff; border: 1px solid {LINE}"
    mark = {"on": "",
            "ok": f'<span style="display: flex; align-items: center; gap: 3px; color: {GREEN}; font-weight: 700; font-size: 12px">{icon("check", 14)}Cobrada</span>',
            "espera": f'<span style="display: flex; align-items: center; gap: 3px; color: {NAVY}; font-weight: 700; font-size: 12px">{icon("pause", 14)}Esperando</span>',
            "lista": f'<span style="color: {INK2}; font-weight: 700; font-size: 12px">Cargada</span>'}[estado]
    return (f'<button type="button" aria-pressed="{"true" if on else "false"}" style="flex: none; height: 58px; border-radius: 6px; padding: 0 12px; display: flex; align-items: center; gap: 10px; text-align: left; {st}">'
            f'{icon(IC[name], 20)}<span style="flex: 1; min-width: 0"><span style="display: block; font-size: 12.5px; opacity: .85; white-space: nowrap">{n} · {name}</span>'
            f'<span style="display: flex; align-items: center; gap: 8px"><b style="font-size: 16px; white-space: nowrap">{monto}</b>{SP}{mark}</span></span></button>')


def marco(size, partes, titulo, centro, resumen, boton, estado, boton_off=False, sub="", salir=None, x=True, agregar=True):
    w, h, z = dims(size)
    wide = w >= 1300
    dw, dh = min(w - 56, 1120), min(h - 68, 610)
    def fila(i, l, v):
        val = ficha("falta", v) if l.startswith("Falta") and v != "$0" else f"<b>{v}</b>"
        return f'<div style="display: flex; align-items: center; gap: 8px; height: 36px; {ROW if i < len(resumen) - 1 else ""}"><span style="flex: 1; white-space: nowrap; overflow: hidden; text-overflow: ellipsis">{l}</span>{val}</div>'
    res = "".join(fila(i, l, v) for i, (l, v) in enumerate(resumen))
    add = (f'<button type="button" style="flex: none; height: 44px; border-radius: 6px; border: 1.5px dashed {NAVY}; background: transparent; color: {NAVY}; font-weight: 700; font-size: 13.5px; display: flex; align-items: center; justify-content: center; gap: 6px">{icon("plus", 16)}Agregar otro pago</button>' if agregar else "")
    sal = salir if salir else btn("Volver al ticket", "sec", None, 38, "justify-content: center")
    dlg = f"""<div role="dialog" aria-label="Cobrar" style="width: {dw}px; height: {dh}px; background: {BG}; border-radius: 10px; overflow: hidden; display: flex; flex-direction: column; border: 1px solid {NAVY2}">
{cabecera(sub, True, x)}
<div style="flex: 1; min-height: 0; display: flex; gap: 12px; padding: 12px">
<div style="flex: none; width: 236px; display: flex; flex-direction: column; gap: 6px">
<h2 style="margin: 0; font-size: 12.5px; font-weight: 700; color: {INK2}; padding: 0 2px 2px">Partes del pago</h2>
{"".join(parte(*p) for p in partes)}{add}
<div style="padding: 6px 2px 0">{ficha(*estado)}</div>
</div>
<div style="flex: 1; min-width: 0; background: {SURF}; border: 1px solid {LINE}; border-radius: 8px; padding: 12px 16px; display: flex; flex-direction: column; gap: 10px">
<div style="flex: none; display: flex; align-items: center; gap: 10px; min-height: 32px"><h2 style="margin: 0; font-size: 16px; font-weight: 800; white-space: nowrap">{titulo}</h2><span style="flex: 1"></span>{btn("Quitar esta parte", "danger", "x", 32)}</div>
{centro}
</div>
<div style="flex: none; width: {290 if wide else 250}px; display: flex; flex-direction: column; gap: 10px">
<div style="background: #fff; border: 1px solid {LINE}; border-radius: 8px; padding: 10px 14px"><div style="font-size: 12.5px; font-weight: 700; color: {INK2}">Total del ticket</div><div style="font-size: 26px; font-weight: 900; letter-spacing: -0.02em; line-height: 1.15">{TOTAL}</div></div>
<div style="background: {SURF}; border: 1px solid {LINE}; border-radius: 8px; padding: 2px 14px">{res}</div>
<div style="padding: 0 2px">{casilla("Imprimir el ticket")}</div>
<span style="flex: 1"></span>
{principal(boton, boton_off)}
{sal}
</div></div></div>"""
    return sobre_caja(size, dlg)


# ------------------------------------------------------------------ un solo medio
def efectivo_c(size, recibio, alt=False, vuelto="$1.367,50"):
    wd = wide_of(size)
    bill = "".join(btn(t + tecla(k, alt), "sec", None, 40, "flex: 1; justify-content: center; font-size: 14.5px") for t, k in (("$1.000", "F5"), ("$2.000", "F6"), ("$10.000", "F7"), ("$20.000", "F8")))
    return (acobrar("A cobrar", TOTAL, "11 artículos", wd) + medios("Efectivo", wd, alt=alt)
            + f'<div style="display: flex; gap: 12px; align-items: flex-end">{field("Recibió", recibio, w=170, suffix="$", fid="rec")}{btn("Justo" + tecla("J", alt), "sec", None, 34)}{btn("Borrar" + tecla("Retroceso", alt), "ghost", None, 34)}'
            + ("</div><div>" if alt else "") + f'<div style="flex: 1; min-width: 0"><div style="{LAB}">Sumar billetes</div><div style="display: flex; gap: 6px">{bill}</div></div></div>'
            + (blanco("Vuelto", vuelto, 44) if vuelto else ""))


def efectivo(size, alt=False):
    c = (efectivo_c(size, "32.000", alt)
         + f'<div style="display: flex; align-items: center; gap: 14px">{fac("no", "<b>Sin factura.</b> El efectivo no se factura salvo que la pida.")}{SP}{casilla("Hacer factura por esta venta" + tecla("C", alt))}</div>'
         + (nota("Así se ve con Alt apretado: cada control muestra su tecla. Al soltar Alt, las insignias se van. Las mismas teclas están en la ayuda.") if alt
            else nota("Cada billete suma a lo recibido. Al cobrar se abre el cajón.")))
    return PG("Efectivo con Alt apretado" if alt else "Efectivo", size, simple(size, c, "Cobrar", alt=alt, ancho=860 if alt else 780))


def efectivo_alt(size): return efectivo(size, True)


def efectivo_falta(size):
    c = (efectivo_c(size, "20.000", vuelto=None)
         + aviso("at", "Falta $10.632,50.", "Corregí lo recibido o pagá el resto con otro medio.")
         + f'<div style="display: flex">{btn("Pagar el resto ($10.632,50) con otro medio", "sec", "plus", 40)}</div>'
         + nota("Al tocarlo se abre el pago en partes: el efectivo queda en $20.000 y aparece la parte 2 por lo que falta, donde se elige el medio."))
    return PG("Efectivo que no alcanza", size, simple(size, c, "Cobrar", boton_off=True, estado=("falta", "Falta $10.632,50")))


def pie_digital(a_mano=True):
    return f'<div style="display: flex; gap: 8px; align-items: center">{btn("Identificar cliente", "sec", "user")}{SP}{btn(A_MANO, "sec", "lock") if a_mano else ""}</div>'


def transferencia(size):
    wd = wide_of(size)
    c = (acobrar("A cobrar por transferencia", TOTAL, "monto exacto", wd) + medios("Transferencia", wd) + cobra()
         + f'<div style="border: 1px solid #C9D6EA; background: {INFO}; border-radius: 6px; padding: 10px 14px; display: flex; gap: 12px; align-items: center"><span style="color: {NAVY}">{icon("info", 22)}</span><div style="flex: 1"><div style="font-size: 13px">Que transfiera el monto exacto a</div><div style="font-size: 26px; font-weight: 800; letter-spacing: -0.01em">elmolino.mp</div></div></div>'
         + fac("ok", f"<b>Se factura sola:</b> Factura C por {TOTAL}, a nombre de El Molino.") + pie_digital())
    return PG("Transferencia", size, simple(size, c, "Esperar transferencia"))


def qr(size):
    wd = wide_of(size)
    c = (acobrar("A cobrar con QR", TOTAL, "", wd) + medios("QR", wd) + cobra()
         + aviso("info", "El cliente escanea el QR impreso de la caja.", "El monto le aparece solo en el celular.")
         + fac("ok", f"<b>Se factura sola:</b> Factura C por {TOTAL}, a nombre de El Molino.") + pie_digital())
    return PG("QR", size, simple(size, c, "Cobrar con QR"))


RECARGO = "Ticket $30.632,50<br>+ recargo $3.675,90"


def cuotas(sel, recargo):
    """F46: el recargo sale de Configuración según las cuotas; en la caja solo se lee."""
    return (f'<div style="display: flex; gap: 14px; align-items: flex-end"><div style="flex: none"><div style="{LAB}">Cuotas</div>{seg(["1", "3", "6"], sel, True)}</div>'
            f'<div style="flex: 1; min-width: 0; height: 32px; display: flex; align-items: center; gap: 6px; font-size: 13px; color: {INK2}">{icon("lock", 15)}<span><b style="color: {INK}">{recargo}</b> · lo fija el Dueño en Configuración</span></div></div>')


def tarjeta_point(size):
    wd = wide_of(size)
    c = (acobrar("A cobrar con tarjeta", "$34.308,40", RECARGO, wd) + medios("Tarjeta", wd) + seg(["Con el Point", "A mano"], 0, True)
         + cobra("Point del mostrador", "Mercado Pago · Local · factura El Molino", "Terminal", "Cambiar la terminal", False)
         + cuotas(1, "Recargo por 3 cuotas: 12 %")
         + fac("ok", "<b>Se factura sola:</b> Factura C por $34.308,40, con el recargo incluido.") + f'<div style="display: flex">{btn("Identificar cliente", "sec", "user")}</div>')
    return PG("Tarjeta con el Point", size, simple(size, c, "Cobrar con el Point"))


def tarjeta_mano(size):
    wd = wide_of(size)
    c = (acobrar("A cobrar con tarjeta", TOTAL, "", wd) + medios("Tarjeta", wd) + seg(["Con el Point", "A mano"], 1, True)
         + f'<div style="display: flex; gap: 12px">{field("Cuenta que cobra", "Posnet Banco Nación", fid="ct", flex="2")}{field("Marca", "Visa débito", fid="mk")}</div>'
         + f'<div style="display: flex; gap: 12px; align-items: flex-start">{field("Lote", "042", fid="lo")}<label style="flex: 1 1 0; min-width: 0; display: flex; flex-direction: column; gap: 3px"><span style="font-size: 12px; font-weight: 600; color: {INK2}">Cupón</span><span style="height: 34px; border: 2px solid {RED}; border-radius: 6px; display: flex; align-items: center; padding: 0 9px"><input value="1187" style="border: 0; outline: 0; width: 100%; font-weight: 500"></span>{err("Ese cupón ya se usó en la venta 1.271.")}</label>{field("Últimos 4", "4471", fid="u4")}</div>'
         + cuotas(0, "1 cuota: sin recargo")
         + fac("ok", "<b>Se factura sola,</b> a nombre del negocio dueño de esa terminal.")
         + nota("Para cuando se cobra con un posnet que el sistema no maneja. Funciona sin internet. Lote y cupón no se pueden repetir."))
    return PG("Tarjeta a mano", size, simple(size, c, "Cobrar", boton_off=True, estado=("err", "Corregí el cupón")))


def fiado(size):
    wd = wide_of(size)
    def r(l, v):
        return f'<div style="display: flex; height: 36px; align-items: center; padding: 0 12px; {ROW}"><span style="flex: 1">{l}</span><b>{v}</b></div>'
    c = (acobrar("Se anota en la cuenta", TOTAL, "", wd) + medios("Fiado", wd)
         + f'<div style="display: flex; align-items: center; gap: 10px; border: 1px solid {LINE}; border-radius: 6px; padding: 8px 12px">{icon("user", 20)}<span style="flex: 1"><b style="display: block; font-size: 16px">Marta Giménez</b><span style="font-size: 12.5px; color: {INK2}">Límite $40.000 · debe desde el 02/12</span></span>{btn("Cambiar cliente", "sec", None, 32)}</div>'
         + f'<div style="border: 1px solid {LINE}; border-radius: 6px">' + r("Debe hoy", "$18.400") + r("Esta compra", TOTAL) + f'<div style="display: flex; height: 44px; align-items: center; padding: 0 12px"><span style="flex: 1; font-weight: 700">Queda en la cuenta</span><span style="display: flex; align-items: center; gap: 6px; color: {RED}">{icon("alert", 16)}<b style="font-size: 19px">$49.032,50</b></span></div></div>'
         + aviso("at", "Pasa su límite por $9.032,50.", "Se puede anotar igual con el PIN del Dueño.") + pin_row("El fiado supera el límite de Marta Giménez.")
         + fac("no", "<b>Sin factura.</b> El fiado se factura cuando lo paga.") + nota("Sin cliente elegido, el botón dice «Elegir cliente». Dentro del límite no pide PIN."))
    return PG("Fiado", size, simple(size, c, "Anotar en su cuenta", boton_off=True, estado=("falta", "Falta el PIN del Dueño")))


# ------------------------------------------------------------------ esperas
def pastilla(t):
    return f'<span style="display: inline-flex; align-items: center; gap: 6px; height: 30px; padding: 0 12px; border-radius: 15px; background: {SEL}; color: {NAVY}; font-weight: 700; font-size: 13.5px; white-space: nowrap">{icon("pause", 15)}{t}</span>'


def espera_box(ic, titulo, detalle, vence, extra=""):
    return (f'<div style="display: flex; align-items: center; gap: 18px; border: 1px solid {LINE}; border-radius: 8px; padding: 16px 18px"><span style="color: {NAVY}">{icon(ic, 54, sw=1.5)}</span>'
            f'<div style="flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 6px"><b style="font-size: 22px; letter-spacing: -0.01em">{titulo}</b><span style="font-size: 13.5px; color: {INK2}">{detalle}</span>'
            f'<div style="display: flex; align-items: center; gap: 10px; margin-top: 2px">{pastilla(vence)}{btn("Revisar ahora", "sec", None, 32)}</div></div></div>{extra}')


def espera_qr(size):
    wd = wide_of(size)
    c = (acobrar("Esperando el pago con QR", TOTAL, "Mercado Pago · Local", wd)
         + espera_box("qr", "Que escanee el QR de la caja", f"Le aparece {TOTAL} en el celular. Cuando paga, la venta se cierra sola: no hace falta tocar nada.", "Vence en 1:42")
         + nota("Mientras espera no se puede cambiar de medio ni sumar productos. Si el cliente se arrepiente, «Cancelar el cobro» deja el ticket como estaba."))
    return PG("Esperando el QR", size, simple(size, c, None, sub="QR", estado=("espera", f"Esperando {TOTAL}"), imprimir=False, volver=None, pie_izq=btn(CANCELAR, "danger", None, 40)))


def espera_transf(size):
    wd = wide_of(size)
    def cand(m, h, op, kind):
        dot = {"on": f'<span style="width: 16px; height: 16px; border-radius: 50%; border: 5px solid {NAVY}; flex: none"></span>', "": f'<span style="width: 16px; height: 16px; border-radius: 50%; border: 1.5px solid {BORDE}; flex: none"></span>', "usada": '<span style="width: 16px; flex: none"></span>'}[kind]
        fin = ficha("falta", "Ya usada en la venta 1.279") if kind == "usada" else ""
        return (f'<label style="display: flex; align-items: center; gap: 12px; height: 46px; padding: 0 12px; {ROW}; {"background: " + SEL + "; box-shadow: inset 4px 0 0 " + NAVY if kind == "on" else ""}">{dot}<b style="font-size: 16px; width: 110px">{m}</b>'
                f'<span style="flex: 1; font-size: 13px; color: {INK2}">{h} · operación {op}</span>{fin}</label>')
    c = (acobrar("A cobrar por transferencia", TOTAL, "elmolino.mp", wd)
         + f'<div><b style="display: block; font-size: 16px">Encontramos 2 transferencias de {TOTAL}</b><span style="font-size: 13px; color: {INK2}">Elegí cuál es la de este cliente. Nunca se elige sola.</span></div>'
         + f'<div role="radiogroup" aria-label="Transferencias encontradas" style="border: 1px solid {LINE}; border-radius: 6px">' + cand(TOTAL, "10:41", "98231455012", "on") + cand(TOTAL, "10:39", "98231440877", "") + cand(TOTAL, "09:30", "98230011342", "usada") + '</div>'
         + f'<div style="display: flex; align-items: center; gap: 10px">{pastilla("Buscamos hasta las 10:47")}{btn("Revisar ahora", "sec", None, 32)}{SP}{btn(A_MANO, "sec", "lock", 32)}</div>'
         + nota("Sin ninguna: «Todavía no llegó. Que transfiera a elmolino.mp.» Con una sola: se muestra igual para confirmar. Si termina el tiempo: «No apareció», y quedan «Ya pagó: cargar a mano» y «Cancelar el cobro»."))
    return PG("Esperando la transferencia", size, simple(size, c, "Confirmar esta transferencia", sub="Transferencia", imprimir=False, volver=None, pie_izq=btn(CANCELAR, "danger", None, 40)))


def repetida(size):
    """T-NUE-154: hay otro cobro por transferencia igual. Sale sobre el cobro a mano o sobre la espera, antes del PIN."""
    def cobro_(q, h, mano=False):
        m = f'<span style="font-size: 12.5px; color: {INK2}; white-space: nowrap">Cargado a mano</span>' if mano else ""
        return f'<li style="display: flex; align-items: center; gap: 10px; min-height: 44px; padding: 4px 12px; {ROW}"><b style="flex: 1">{q}</b>{m}<span style="font-size: 13.5px; white-space: nowrap">{h}</span></li>'
    m = modal("¿Es la misma transferencia?",
              f'<span style="font-size: 14px">Ya hay 2 cobros por transferencia de <b>{TOTAL}</b> en esta cuenta:</span>'
              + f'<ul style="list-style: none; margin: 0; padding: 0; border: 1px solid {LINE}; border-radius: 6px">' + cobro_("Venta 1.279", "hoy 10:39", True) + cobro_("Pago de una cuenta", "hoy 09:30") + '</ul>'
              + '<span style="font-size: 14px">Mirá la hora en el comprobante del cliente.</span>'
              + nota("Con uno solo: «Ya hay un cobro por transferencia de…». Enter no elige: hay que tocar un botón o llegar con Tab. Esc es «Es la misma: volver». Queda anotado quién dijo que es otra. No pide otro PIN."),
              SP + btn("Es la misma: volver", "sec") + btn("Es otra: cobrar", "pri"), 480)
    return PG("¿Es la misma transferencia?", size, sobre_caja(size, m))


def espera_point(size):
    wd = wide_of(size)
    c = (acobrar("Esperando el pago con tarjeta", "$34.308,40", RECARGO, wd)
         + espera_box("card", "Pasá la tarjeta por el Point", "Point del mostrador · 3 cuotas. Seguí las instrucciones de la terminal.", "Vence en 2:15")
         + nota("Otros estados: «Cancelando en el Point…», «La terminal está ocupada con otro cobro.», «El Point no responde» (ofrece «Ya pagó: cargar a mano»)."))
    return PG("Esperando el Point", size, simple(size, c, None, sub="Tarjeta con el Point", estado=("espera", "Esperando $34.308,40"), imprimir=False, volver=None, pie_izq=btn(CANCELAR, "danger", None, 40)))


def espera_fallas(size):
    """F40/F54: en la pantalla real sale una sola falla, con un solo botón principal. Las demás van como nota de diseño."""
    wd = wide_of(size)
    def otra(t, d, acc):
        return f'<div style="display: flex; gap: 10px; align-items: baseline; font-size: 12.5px"><b style="flex: none; width: 250px">{t}</b><span style="flex: 1; color: {INK2}">{d}</span><span style="flex: none; width: 230px; font-weight: 600">{acc}</span></div>'
    otras = (f'<div data-nota-de-diseno style="border: 1.5px dotted #6B3FA0; border-radius: 6px; padding: 10px 12px; display: flex; flex-direction: column; gap: 7px"><b style="font-size: 12px; color: #6B3FA0">Nota de diseño · no va en la pantalla. Las otras fallas usan este mismo lugar, de a una:</b>'
             + otra("Mercado Pago rechazó el pago.", "El cliente puede probar con otra tarjeta o cuenta.", "Cobrar de nuevo con QR")
             + otra("Mercado Pago no responde.", "No sabemos si pagó. Miralo en el celular del cliente antes de seguir.", "Revisar ahora · Ya pagó: cargar a mano")
             + otra("Mercado Pago pide esperar un momento.", "Volvemos a revisar en 8 segundos. No hace falta tocar nada.", "Solo «Cancelar el cobro»")
             + otra("El Point no responde.", "Fijate si la terminal está prendida.", "Cobrar de nuevo con el Point") + '</div>')
    c = (acobrar("A cobrar con QR", TOTAL, "Mercado Pago · Local", wd) + medios("QR", wd)
         + aviso("err", "El QR venció sin pago.", "No se cobró nada. Podés cobrar de nuevo o elegir otro medio acá arriba.") + otras
         + nota("Cobrar de nuevo siempre arma un cobro nuevo: nunca se repite el anterior a ciegas. Cargar a mano pide el PIN del Dueño si opera un Cajero."))
    return PG("Cuando la espera falla", size, simple(size, c, "Cobrar de nuevo con QR", sub="QR", estado=("falta", f"Falta {TOTAL}"), imprimir=False))


def sin_internet(size):
    wd = wide_of(size)
    c = (acobrar("A cobrar", TOTAL, "11 artículos", wd) + medios("Efectivo", wd, off=("QR",)) + aviso("off", "Sin internet.", "El QR y el Point no andan. La transferencia y la tarjeta se pueden cargar a mano.")
         + f'<div style="border: 1px solid {LINE}; border-radius: 6px">'
         + "".join(f'<div style="display: flex; align-items: center; gap: 10px; height: 36px; padding: 0 12px; {ROW}"><span style="display: flex; color: {c_}">{icon(i_, 16)}</span><b style="width: 120px">{n}</b><span style="font-size: 13px; color: {INK2}">{d}</span></div>'
                   for n, d, c_, i_ in (("Efectivo", "Anda normal.", GREEN, "check"), ("Fiado", "Anda normal.", GREEN, "check"), ("Transferencia", "A mano: mirás el comprobante en el celular del cliente.", AMB, "alert"), ("Tarjeta", "A mano, con el posnet: lote y cupón.", AMB, "alert"), ("QR", "No se puede hasta que vuelva internet.", INK2, "wifi")))
         + '</div>' + fac("at", "<b>Las facturas esperan.</b> Se hacen solas cuando vuelve internet; el ticket sale con «Comprobante en trámite».")
         + nota("Un medio sin cuenta configurada o apagado se ve igual que el QR de arriba, y al tocarlo explica por qué: «No hay ninguna cuenta para cobrar con QR.»"))
    return PG("Sin internet", size, simple(size, c, "Cobrar", sub="Sin internet"))


# ------------------------------------------------------------------ pago en partes
ESTADOS = "Una parte en efectivo o fiado queda «Cargada» y se cobra al final, con el botón. Una parte por Mercado Pago o tarjeta pasa a «Cobrada» apenas entra la plata."


def mixto(size):
    wd = wide_of(size)
    c = (acobrar("A cobrar ahora · parte 2", TRANSF, "monto exacto", wd) + medios("Transferencia", wd)
         + f'<div style="display: flex; gap: 12px; align-items: flex-end">{field("Monto de esta parte", "20.632,50", w=190, suffix="$", fid="monto")}<span style="font-size: 13px; color: {INK2}; padding-bottom: 8px">Es lo que falta después del efectivo.</span></div>'
         + cobra(det="factura El Molino", marca=wd, cambiar="Cambiar la cuenta" if wd else "Cambiar") + fac("ok", f"<b>Se factura la parte digital:</b> Factura C por {TRANSF}. El efectivo no se factura.")
         + f'<div style="display: flex">{btn("Identificar cliente", "sec", "user")}</div>' + SP + nota(ESTADOS))
    return PG("Pago en partes", size, marco(size, [(1, "Efectivo", EFECTIVO, "lista"), (2, "Transferencia", TRANSF, "on")], "Parte 2 · Transferencia", c, [("Efectivo", EFECTIVO), ("Transferencia", TRANSF), ("Falta cobrar", "$0")], "Esperar transferencia", ("ok", "Completo: no falta nada"), sub="Pago en 2 partes"))


def mixto_falta(size):
    wd = wide_of(size)
    c = (acobrar("A cobrar ahora · parte 3", "$5.000", "sin recargo", wd) + medios("Tarjeta", wd) + seg(["Con el Point", "A mano"], 0, True)
         + f'<div style="display: flex; gap: 12px; align-items: flex-start"><label style="width: 190px; display: flex; flex-direction: column; gap: 3px"><span style="font-size: 12px; font-weight: 600; color: {INK2}">Monto de esta parte</span><span style="height: 34px; border: 2px solid {NAVY}; border-radius: 6px; display: flex; align-items: center; padding: 0 9px"><input value="5.000" style="border: 0; outline: 0; width: 100%; font-weight: 500"><span style="color: {INK2}">$</span></span></label>{btn("Poner lo que falta: $10.632,50", "sec", None, 34, "margin-top: 19px")}</div>'
         + aviso("at", "Las partes suman $25.000. Faltan $5.632,50.", "Subí esta parte o agregá otro pago.")
         + aviso("info", "Ya cobraste $10.000 con QR.", "Para salir del cobro primero hay que devolverlos.")
         + SP + nota("Reglas del pago en partes: hasta 5; no se repite el mismo medio con la misma cuenta; las que van por Mercado Pago se cobran de a una; lo ya cobrado no se toca: si algo falla, se reabre solo por lo que falta. " + ESTADOS))
    return PG("Partes que no suman", size, marco(size, [(1, "Efectivo", EFECTIVO, "lista"), (2, "QR", "$10.000", "ok"), (3, "Tarjeta", "$5.000", "on")], "Parte 3 · Tarjeta", c, [("Efectivo", EFECTIVO), ("QR · ya cobrado", "$10.000"), ("Tarjeta", "$5.000"), ("Falta cobrar", "$5.632,50")], "Cobrar con el Point", ("falta", "Falta $5.632,50"), boton_off=True, sub="Pago en 3 partes",
                                                   x=False, salir=btn("Devolver los $10.000 y salir", "danger", None, 38, "justify-content: center")))


# ------------------------------------------------------------------ pasos dentro de la ventana (F41: nunca ventana sobre ventana)
def paso(size, titulo, cuerpo, boton, sub="Transferencia · " + TOTAL, off=False):
    c = f'<h2 style="margin: 0; font-size: 19px; font-weight: 800">{titulo}</h2>' + cuerpo
    return simple(size, c, boton, sub=sub, boton_off=off, imprimir=False, volver="Volver al cobro", ancho=680, ancho_boton=None)


def opcion(nombre, det, on, extra="", avis=""):
    dot = (f'<span style="width: 16px; height: 16px; border-radius: 50%; border: 5px solid {NAVY}; flex: none"></span>' if on else f'<span style="width: 16px; height: 16px; border-radius: 50%; border: 1.5px solid {BORDE}; flex: none"></span>')
    return (f'<label style="border: 1px solid {BORDE if not on else NAVY}; {"box-shadow: inset 4px 0 0 " + NAVY + "; background: " + SEL if on else "background: #fff"}; border-radius: 6px; min-height: 50px; padding: 6px 12px; display: flex; gap: 10px; align-items: center">{dot}'
            f'<span style="flex: 1; min-width: 0"><b style="display: block; line-height: 1.25">{nombre}</b><span style="display: block; font-size: 12.5px; color: {INK2}">{det}</span>{avis}</span>{extra}</label>')


SUG = f'<span style="border: 1px solid {NAVY}; color: {NAVY}; border-radius: 4px; padding: 0 6px; font-size: 12px; font-weight: 700; background: #fff">Sugerida</span>'


def negocio(size):
    c = (f'<span style="font-size: 13.5px">Ya viene elegida la que conviene. Cambiala solo si el cliente pide pagar a otra cuenta.</span>'
         + f'<div role="radiogroup" aria-label="Cuenta que cobra" style="display: flex; flex-direction: column; gap: 6px">'
         + opcion("Mercado Pago · Local", "elmolino.mp · factura El Molino", True, SUG)
         + opcion("Mercado Pago · Verdulería", "verdu.molino · factura Verdulería", False, "", f'<span style="display: block; margin-top: 2px">{ficha("falta", "No factura Fiambrería ni Panadería, y el ticket lleva de los dos")}</span>') + '</div>'
         + nota("Con «Hacer factura por esta venta» en efectivo o fiado es el mismo paso, con el título «Negocio que hace la factura» y los negocios en lugar de las cuentas. El tope anual de cada negocio lo ve solo el Dueño, en Configuración y en Hoy."))
    return PG("Cambiar la cuenta que cobra", size, paso(size, "Cuenta que cobra", c, "Usar Mercado Pago · Local"))


def receptor(size):
    c = (aviso("at", "Esta venta pasa el tope para facturar sin datos.", "Hace falta el documento del cliente.")
         + f'<div><div style="{LAB}">Documento</div>{seg(["DNI", "CUIT", "CUIL"], 0, True)}</div>'
         + f'<div style="display: flex; gap: 12px; align-items: flex-start"><label style="flex: 1; display: flex; flex-direction: column; gap: 3px"><span style="font-size: 12px; font-weight: 600; color: {INK2}">Número</span><span style="height: 34px; border: 2px solid {RED}; border-radius: 6px; display: flex; align-items: center; padding: 0 9px"><input value="2845112" style="border: 0; outline: 0; width: 100%; font-weight: 500"></span>{err("Al DNI le falta un número.")}</label>{field("Condición frente al IVA", "Consumidor final", fid="iva")}</div>'
         + nota("Con «Identificar cliente» es opcional y se puede saltear. Una vez cargado no se cambia en este cobro."))
    return PG("Datos para la factura", size, paso(size, "Datos del cliente para la factura", c, "Seguir con el cobro", off=True))


def rubro(size):
    c = (f'<span style="font-size: 13.5px"><b>Mercado Pago · Verdulería</b> no puede facturar <b>Fiambrería</b> ni <b>Panadería</b>, y el ticket lleva productos de esos rubros.</span>'
         + f'<div role="radiogroup" aria-label="Qué hacer" style="display: flex; flex-direction: column; gap: 6px">' + opcion("Cobrar con Mercado Pago · Local", "Factura todos los rubros del ticket.", True, SUG) + opcion("Cobrar igual con Verdulería", "Queda anotado quién lo confirmó.", False) + '</div>'
         + nota("Aparece al elegir una cuenta que no factura algún rubro del ticket. No pide PIN."))
    return PG("Rubro que la cuenta no factura", size, paso(size, "Esta cuenta no puede facturar todo", c, "Seguir con Mercado Pago · Local"))


def registrando(size):
    """F35: sin X, sin fondo que se transparente, con algo que se mueve y un tiempo esperable."""
    barra = f'<div role="progressbar" aria-label="Registrando" style="width: 320px; height: 6px; border-radius: 3px; background: {LINE}; overflow: hidden"><div style="width: 38%; height: 100%; margin-left: 31%; border-radius: 3px; background: {NAVY}"></div></div>'
    c = (f'<div style="display: flex; flex-direction: column; align-items: center; gap: 12px; text-align: center; padding: 34px 0 26px"><b style="font-size: 26px">Registrando el cobro…</b>{barra}'
         f'<span style="font-size: 13.5px; color: {INK2}; max-width: 420px">Suele tardar menos de 5 segundos. No apagues la PC: la ventana se cierra sola.</span></div>'
         + nota("La barra va y viene mientras se guarda; la ventana no tiene X ni «Volver». Si el ticket cambió mientras tanto, vuelve al cobro con «El ticket cambió mientras se cobraba. Revisá el total y volvé a cobrar.»"))
    return PG("Registrando el cobro", size, simple(size, c, None, sub="Transferencia · " + TOTAL, imprimir=False, volver=None, x=False, lector=False, ancho=640, pie_izq=ficha("espera", "Lleva 2 segundos")))


GRUPOS = [
    ("Un solo medio", [("Efectivo", efectivo, (1920, 1024)), ("Efectivo-con-Alt", efectivo_alt, (1920,)), ("Efectivo-falta", efectivo_falta, (1920,)), ("Transferencia", transferencia, (1920,)), ("QR", qr, (1920,)), ("Tarjeta-Point", tarjeta_point, (1920,)), ("Tarjeta-a-mano", tarjeta_mano, (1920,)), ("Fiado", fiado, (1920,))]),
    ("Esperando el pago, errores y sin internet", [("Espera-QR", espera_qr, (1920,)), ("Espera-transferencia", espera_transf, (1920,)), ("Espera-Point", espera_point, (1920,)), ("Espera-fallas", espera_fallas, (1920,)), ("Sin-internet", sin_internet, (1920,)), ("Transferencia-repetida", repetida, (1920,))]),
    ("Pago en partes y pasos de la factura", [("Mixto", mixto, (1920, 1024)), ("Mixto-falta", mixto_falta, (1920,)), ("Negocio", negocio, (1920,)), ("Receptor", receptor, (1920,)), ("Rubro", rubro, (1920,)), ("Registrando", registrando, (1920,))]),
]
