"""Tanda 3a · Caja: venta y sus estados, ventanas de la caja, ventas hechas y visor."""
from common import *
from a import NAVY, NAVY2, BG, SURF, LINE, INK, INK2, YEL, RED, GREEN, RUB, chip, btn, field, rail, header
from sistema import aviso, AMB, BORDE, SEL, INFO

NUEVO = f'<span style="border: 1.5px solid {NAVY}; color: {NAVY}; background: #fff; border-radius: 4px; padding: 0 5px; font-size: 10.5px; font-weight: 800; letter-spacing: .04em; white-space: nowrap">NUEVO</span>'
ROW = "border-bottom: 1px solid #E6EAF0"


def kbd(k):
    return f'<kbd style="font-family: inherit; background: {INK}; color: #fff; border-radius: 4px; padding: 1px 6px; font-size: 11.5px; font-weight: 700; white-space: nowrap">{k}</kbd>'


def pill(ic, t, kind="modo"):
    c, bg = {"modo": (NAVY, SEL), "off": ("#3F4854", "#E4E7EB"), "at": (AMB, "#FFF1D6")}[kind]
    return f'<span style="display: flex; align-items: center; gap: 6px; height: 28px; padding: 0 10px; border-radius: 14px; background: {bg}; color: {c}; font-weight: 700; font-size: 12.5px; white-space: nowrap">{icon(ic, 15)}{t}</span>'


def ibtn(lab, ic, s=26):
    return f'<button type="button" aria-label="{lab}" title="{lab}" style="width: {s}px; height: {s}px; flex: none; border-radius: 5px; border: 1px solid {BORDE}; background: #fff; display: flex; align-items: center; justify-content: center">{icon(ic, 14)}</button>'


def fchips(ops, sel=0):
    return '<div role="group" style="display: flex; gap: 6px; flex-wrap: wrap">' + "".join(f'<button type="button" aria-pressed="{"true" if i == sel else "false"}" style="height: 28px; padding: 0 11px; border-radius: 14px; border: 1px solid {NAVY if i == sel else BORDE}; background: {NAVY if i == sel else "#fff"}; color: {"#fff" if i == sel else INK}; font-size: 12.5px; font-weight: 600; white-space: nowrap">{t}</button>' for i, t in enumerate(ops)) + '</div>'


def caja_body(w, estado="venta", modo="Escaneo", aviso_html="oferta", chips="", cliente=None, factura=False, codigo="", centro=None, panel="rapidos", total=TOTAL, items=TICKET, pie_extra="", alt=False, encabezado=None, dueno=False):
    def k(t, claro=False):
        b = kbd(t).replace(f"background: {INK}; color: #fff", f"background: #fff; color: {INK}") if claro else kbd(t)
        return (" " + b) if alt else ""
    wide = w >= 1300
    pw = 480 if wide else 292
    cols = 3 if wide else 2
    rows = ""
    for i, (c, d, det, imp, r) in enumerate(items):
        last = i == len(items) - 1
        bg = f"background: {SEL}; box-shadow: inset 4px 0 0 {NAVY}" if last else ""
        ctl = f'<span style="display: flex; gap: 4px">{ibtn("Quitar uno", "minus")}{ibtn("Sumar uno", "plus")}</span>' if last else ""
        quitar = (f'<button type="button" aria-label="Quitar del ticket" title="Quitar del ticket" style="width: 26px; height: 26px; flex: none; margin-left: 2px; border-radius: 5px; border: 1px solid #D9A19C; background: #fff; color: {RED}; display: flex; align-items: center; justify-content: center">{icon("x", 14)}</button>' if last else '<span style="width: 26px; flex: none; margin-left: 2px"></span>')
        rows += (f'<div role="row" style="display: flex; align-items: center; gap: 10px; height: 38px; padding: 0 14px; {ROW}; {bg}">'
                 f'{chip(r)}<span style="width: 68px; flex: none; font-weight: 700; text-align: right">{c}</span>'
                 f'<span style="flex: 1; min-width: 0; font-weight: {700 if last else 500}; white-space: nowrap; overflow: hidden; text-overflow: ellipsis">{d}</span>'
                 f'{ctl}<span style="width: 118px; flex: none; color: {INK2}; font-size: 12.5px; text-align: right; white-space: nowrap">{det}</span>'
                 f'<span style="width: 92px; flex: none; text-align: right; font-weight: 700">{imp}</span>{quitar}</div>')
    if centro is not None:
        rows = centro
    quick = ""
    for n, p, r, cod in RAPIDOS[: (18 if wide else 16)]:
        quick += (f'<button type="button" style="height: 62px; border: 1px solid {LINE}; border-radius: 6px; background: #fff; text-align: left; padding: 6px; display: flex; gap: 6px; align-items: flex-start">'
                  f'{chip(r, 18)}<span style="flex: 1; min-width: 0; height: 100%; display: flex; flex-direction: column; justify-content: space-between"><span style="font-weight: 600; font-size: 13px; line-height: 1.2">{n}</span>'
                  f'<span style="display: flex; align-items: baseline; gap: {2 if alt else 6}px"><b style="font-size: {12 if alt else 12.5}px; color: {NAVY}; white-space: nowrap">{p}</b><span style="flex: 1"></span>{"" if (not wide and "/100" in p and not alt) else f'<span style="font-size: 11px; color: {INK2}; white-space: nowrap">{kbd(cod.replace("PLU ", "")) if alt else cod.replace("PLU ", "")}</span>'}</span></span></button>')
    tabs = "".join(f'<button type="button" role="tab" style="height: 30px; padding: 0 9px; border: 0; border-radius: 5px; font-size: 12.5px; font-weight: 600; white-space: nowrap; background: transparent; {"background: " + NAVY + "; color: #fff" if i == 0 else "color: " + INK2}">{t}{k(str(i + 1))}</button>' for i, t in enumerate(TABS))
    off = estado == "sin_turno"
    mp = {"Escaneo": pill("barcode", "Modo Escaneo"), "Búsqueda": pill("search", "Modo Búsqueda"), "Ventana": pill("barcode", "Lector en pausa", "off")}[modo]
    if off:
        mp = pill("lock", "Caja cerrada", "off")
    head_r = (f'{mp}{chips}<span style="flex: 1"></span>{btn("Notas · 1", "ghost", "note", 32)}{btn("Teclas" + k("H"), "ghost", "keyboard", 32)}{btn("Caja y turno", "sec", "down", 32)}')
    av = {"oferta": aviso("info", "Llevando 100 g de queso cremoso: $300 menos.", "Oferta porque lleva 350 g de jamón cocido." if wide else "", "Agregar"), None: ""}.get(aviso_html, aviso_html)
    if av:
        av = f'<div style="margin: 0 12px 10px">{av}</div>'
    cli = (f'<button type="button" style="height: 36px; padding: 0 12px; border-radius: 6px; border: 1px solid {NAVY}; background: {SEL}; font-weight: 600; font-size: 13.5px; display: flex; align-items: center; gap: 6px; white-space: nowrap">{icon("user", 16)}{cliente}</button>' if cliente else btn("Cliente" + k("W"), "sec", "user"))
    sin = off or estado == "vacio"
    fac = "" if sin else (f'<button type="button" aria-pressed="{"true" if factura else "false"}" style="height: 24px; padding: 0 9px; border-radius: 5px; border: 1.5px solid {NAVY2}; background: {NAVY2 if factura else "transparent"}; color: {"#fff" if factura else NAVY2}; font-weight: 700; font-size: 12px; display: flex; align-items: center; gap: 4px; white-space: nowrap">{icon("check", 13) if factura else ""}{"Con factura" if factura else "Pedir factura"}{k("C", factura)}</button>')
    dis = f"background: #C9CED6; color: #5B6573" if sin else f"background: {NAVY}; color: #fff"
    banda = f"background: {BG}; color: {INK2}; border-top: 1px solid {LINE}" if sin else f"background: {YEL}; color: {NAVY2}"
    enc = encabezado or '<span style="width: 20px; flex: none"></span><span style="width: 68px; flex: none; text-align: right">Cantidad</span><span style="flex: 1">Producto</span><span style="width: 118px; flex: none; text-align: right">Precio</span><span style="width: 92px; flex: none; text-align: right">Importe</span><span style="width: 26px; flex: none; margin-left: 2px"></span>'
    cod_st = f"border: 1px solid {BORDE}; background: {BG}" if off else f"border: 2px solid {NAVY}"
    ph = "Abrí la caja para escanear" if off else ("Buscá por nombre" if modo == "Búsqueda" else "Escaneá o escribí un código")
    der = {"rapidos": f"""<div role="tablist" style="display: flex; flex-wrap: wrap; gap: 2px; padding: 8px 8px 6px; border-bottom: 1px solid {LINE}">{tabs}</div>
<div style="flex: 1; min-height: 0; display: grid; grid-template-columns: repeat({cols}, minmax(0, 1fr)); gap: 6px; padding: 8px; align-content: start; {"opacity: .45" if off else ""}">{quick}</div>
<div style="padding: 0 12px 8px; font-size: 12px; color: {INK2}">El número gris es el código del producto: escribilo y apretá Enter.</div>
<a href="#" style="display: flex; align-items: center; gap: 8px; padding: 10px 12px; border-top: 1px solid {LINE}; color: {INK}; text-decoration: none; font-weight: 600; font-size: 13px">{icon("transfer", 16, NAVY)}Cobros recibidos<span style="margin-left: auto; white-space: nowrap; background: {NAVY}; color: #fff; border-radius: 10px; padding: 1px 8px; font-size: 12px; font-weight: 700">2 nuevos</span></a>"""}.get(panel, panel)
    r_ = rail("Caja", w, dueno)
    if dueno:
        r_ = r_.replace("Ana · Cajero", "Carlos · Dueño").replace("Turno desde las 08:02", "Turno de Ana desde las 08:02")
    if off:
        r_ = r_.replace("Turno de Ana desde las 08:02", "Sin turno abierto").replace("Turno desde las 08:02", "Sin turno abierto")
    return f"""{r_}
<div style="flex: 1; min-width: 0; display: flex; flex-direction: column">
{header("Caja", head_r)}
<div style="flex: 1; min-height: 0; display: flex; gap: 12px; padding: 12px">
<section aria-label="Ticket" style="flex: 1; min-width: 0; background: {SURF}; border: 1px solid {LINE}; border-radius: 8px; display: flex; flex-direction: column; overflow: hidden">
<div style="display: flex; gap: 8px; padding: 10px 12px; border-bottom: 1px solid {LINE}">
<label style="flex: 1; height: 40px; {cod_st}; border-radius: 6px; display: flex; align-items: center; gap: 8px; padding: 0 10px">{icon("search" if modo == "Búsqueda" else "barcode", 18, NAVY)}<input aria-label="Código" value="{codigo}" placeholder="{ph}" style="border: 0; outline: 0; background: transparent; width: 100%; font-size: 15px; font-weight: 600"></label>
{btn("Buscar" + k("M"), "sec", "search", 40)}{btn("Consultar precio" + k("V"), "sec", "tag", 40)}
</div>
<div style="display: flex; align-items: center; gap: 10px; height: 26px; flex: none; padding: 0 14px; background: {NAVY}; color: #fff; font-size: 11.5px; font-weight: 700">
{enc}</div>
<div role="table" aria-label="Productos del ticket" style="flex: 1; min-height: 0; overflow: hidden; position: relative">{rows}</div>
{av}
<div style="display: flex; gap: 8px; align-items: center; padding: 0 12px 10px; {"opacity: .45" if off else ""}">
{cli}{btn("En espera · 2" + k("Q"), "sec", "pause")}{btn(("Descuento o recargo" if wide else "Descuento") + k("D") + k("E"), "sec", "percent")}{btn("Más", "sec", "dots")}
</div>
<div style="flex: none; {banda}; display: flex; align-items: center; gap: 16px; padding: 12px 14px">
<div style="flex: 1; min-width: 0"><div style="font-size: 12.5px; font-weight: 700"><span style="display: flex; align-items: center; gap: 10px">{"Total" if estado != "venta" else "Total · " + ARTICULOS}{fac}</span></div>
<div style="font-size: 44px; font-weight: 900; letter-spacing: -0.03em; line-height: 1.05">{total}</div></div>
<button type="button" {"disabled" if sin else ""} style="height: 64px; padding: 0 28px; border-radius: 8px; border: 0; font-size: 22px; font-weight: 800; {dis}">Cobrar{k("Espacio", True)}</button>
</div>
</section>
<aside aria-label="Panel derecho" style="flex: none; width: {pw}px; background: {SURF}; border: 1px solid {LINE}; border-radius: 8px; display: flex; flex-direction: column; overflow: hidden">{der}</aside>
</div></div>"""


def P(title, w, body):
    if w == 1536:
        return page(f"Caja · {title} · 1920", w, body, BG, INK, h=864, zoom=1.25)
    return page(f"Caja · {title} · {w}", w, body, BG, INK)


def con_modal(w, modal, **kw):
    kw.setdefault("modo", "Ventana"); kw.setdefault("aviso_html", None)
    return (f'<div style="flex: 1; min-width: 0; display: flex; position: relative">{caja_body(w, **kw)}'
            f'<div style="position: absolute; inset: 0; background: rgba(20, 32, 46, .55); display: flex; align-items: center; justify-content: center">{modal}</div></div>')


def modal(titulo, cuerpo, pie, mw=440, sub=""):
    s = f'<span style="font-size: 12.5px; color: #D7E0EE; white-space: nowrap">{sub}</span>' if sub else ""
    return (f'<div role="dialog" aria-label="{titulo}" style="width: {mw}px; max-height: 720px; background: #fff; border-radius: 10px; border: 1px solid {NAVY2}; overflow: hidden; display: flex; flex-direction: column">'
            f'<div style="flex: none; height: 46px; background: {NAVY}; color: #fff; display: flex; align-items: center; gap: 10px; padding: 0 6px 0 16px"><h1 style="margin: 0; font-size: 16px; font-weight: 800; white-space: nowrap">{titulo}</h1>{s}<span style="flex: 1"></span>'
            f'<button type="button" aria-label="Cerrar" style="width: 34px; height: 34px; border: 0; border-radius: 6px; background: transparent; color: #fff; display: flex; align-items: center; justify-content: center">{icon("x", 18)}</button></div>'
            f'<div style="flex: 1; min-height: 0; padding: 14px 16px; display: flex; flex-direction: column; gap: 12px">{cuerpo}</div>'
            f'<div style="flex: none; display: flex; align-items: center; gap: 8px; padding: 10px 16px; border-top: 1px solid {LINE}; background: {BG}">{pie}</div></div>')


def seg(ops, sel=0, small=False):
    out = "".join(f'<button type="button" aria-pressed="{"true" if i == sel else "false"}" style="flex: 1 1 auto; height: {32 if small else 36}px; padding: 0 12px; border: 1px solid {NAVY if i == sel else BORDE}; margin-left: -1px; font-weight: 600; font-size: 13.5px; white-space: nowrap; background: {NAVY if i == sel else "#fff"}; color: {"#fff" if i == sel else INK}">{t}</button>' for i, t in enumerate(ops))
    return f'<div role="group" style="display: flex; padding-left: 1px">{out}</div>'


def radio(t, on=False, sub=""):
    d = f"border: 5px solid {NAVY}" if on else f"border: 1.5px solid {BORDE}"
    s = f'<span style="color: {INK2}; font-size: 12.5px">{sub}</span>' if sub else ""
    return f'<label style="display: flex; align-items: center; gap: 8px; height: 30px; font-size: 13.5px"><span style="flex: none; width: 16px; height: 16px; border-radius: 50%; {d}"></span>{t}{s}</label>'


def pin_row(t="Pide el PIN del Dueño y queda registrado."):
    dots = f'<span style="width: 132px; height: 34px; border: 2px solid {NAVY}; border-radius: 6px; background: #fff; display: flex; align-items: center; padding: 0 10px; font-size: 19px; letter-spacing: .2em; box-sizing: border-box">••<span style="width: 1.5px; height: 18px; background: {NAVY}"></span></span>'
    return f'<div style="display: flex; align-items: center; gap: 10px; padding: 8px 10px; border: 1px solid {LINE}; border-radius: 6px; background: {BG}"><span style="color: {INK2}; display: flex">{icon("lock", 17)}</span><span style="flex: 1; font-size: 12.5px; color: {INK2}">{t}</span><span role="group" aria-label="PIN del Dueño" style="display: flex; gap: 5px">{dots}</span></div>'


def err(t):
    return f'<span style="display: flex; align-items: center; gap: 4px; font-size: 12px; font-weight: 600; color: {RED}">{icon("alert", 13)}{t}</span>'


def quick_row(ops):
    return '<div style="display: flex; gap: 6px">' + "".join(btn(o, "sec", None, 32, "flex: 1; justify-content: center") for o in ops) + '</div>'


def big(v, lab):
    return f'<div style="background: {YEL}; color: {NAVY2}; border-radius: 6px; padding: 8px 12px"><div style="font-size: 12px; font-weight: 700">{lab}</div><div style="font-size: 30px; font-weight: 900; letter-spacing: -0.03em; line-height: 1.1">{v}</div></div>'


ANOT = "#6B3FA0"
_MARCAS = (": «", "» · «", "el aviso es «", "es el mismo paso", "La barra va y viene", "Sale al elegir", "Reglas del pago en partes", "Los botones no llevan", "se ve gris con «", "Sin cliente elegido", "Otros estados", "Otros momentos", "Así se ve", "Se abre desde", "Son dos casos", "Vacío:", "Sin nada")


def anot(t):
    """Nota de diseño: explica estados que no están dibujados. No va en la pantalla real."""
    return f'<p data-nota-de-diseno style="margin: 0; font-size: 12px; font-style: italic; color: {ANOT}; border-left: 3px dotted {ANOT}; padding-left: 8px"><b style="font-style: normal">Nota de diseño · no va en la pantalla.</b> {t}</p>'


def nota(t):
    if any(m in t for m in _MARCAS):
        return anot(t)
    return f'<p style="margin: 0; font-size: 12.5px; color: {INK2}">{t}</p>'


SP = '<span style="flex: 1"></span>'

# ------------------------------------------------------------------ venta y estados
def venta(w):
    return P("Venta", w, caja_body(w, cliente="Marta Giménez · debe $18.400" if w >= 1300 else "Marta G. · $18.400", factura=True))


def quitado(w):
    a = (f'<div role="status" style="display: flex; align-items: center; gap: 10px; padding: 8px 10px; border: 1px solid {BORDE}; background: {BG}; border-radius: 6px"><span style="display: flex; color: {INK2}">{icon("x", 18)}</span>'
         f'<span style="flex: 1; font-size: 13px"><b>Quitaste Galletitas Criollitas 3 u. ($2.350).</b> <span style="color: {INK2}">Se puede deshacer hasta el próximo producto.</span></span>{NUEVO}{btn("Deshacer", "sec", None, 30)}</div>')
    return P("Después de quitar un renglón", w, caja_body(w, items=TICKET[:-1], aviso_html=a, total="$28.282,50").replace("Total · 11 artículos", "Total · 10 artículos"))


def vacio(w):
    c = (f'<div style="height: 100%; display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 10px; text-align: center; padding: 0 24px">'
         f'<span style="display: flex; align-items: center; gap: 6px; color: {GREEN}; font-weight: 700">{icon("check", 18)}Venta 1.284 cobrada</span>'
         f'<div style="font-size: 15px; font-weight: 700">Vuelto</div><div style="font-size: 56px; font-weight: 900; letter-spacing: -0.03em; line-height: 1">$1.367,50</div>'
         f'<div style="font-size: 13.5px; color: {INK2}">Total $30.632,50 · pagó $32.000 en efectivo · 10:42</div>'
         f'<div style="display: flex; gap: 8px; margin-top: 6px">{btn("Reimprimir el ticket", "sec", "printer")}{btn("Ver la venta", "sec")}</div>'
         f'<div style="font-size: 13px; color: {INK2}; margin-top: 10px">Escaneá un producto para empezar la próxima venta.</div></div>')
    return P("Después de cobrar", w, caja_body(w, estado="vacio", centro=c, aviso_html=None, total="$0"))


def vacio_digital(w):
    def fila(t, v):
        return f'<div style="display: flex; align-items: center; gap: 10px; height: 34px; padding: 0 12px; {ROW}"><span style="flex: 1; text-align: left">{t}</span>{v}</div>'
    ok = f'<span style="display: flex; align-items: center; gap: 4px; color: {GREEN}; font-weight: 700; font-size: 12.5px">{icon("check", 14)}'
    c = (f'<div style="height: 100%; display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 10px; text-align: center; padding: 0 24px">'
         f'<span style="display: flex; align-items: center; gap: 6px; color: {GREEN}; font-weight: 700">{icon("check", 18)}Venta 1.285 cobrada</span>'
         f'<div style="font-size: 15px; font-weight: 700">Entró el pago con QR</div><div style="font-size: 56px; font-weight: 900; letter-spacing: -0.03em; line-height: 1">$30.632,50</div>'
         f'<div style="font-size: 13.5px; color: {INK2}">Mercado Pago · MP Local · 10:44 · no hay vuelto</div>'
         f'<div style="width: 100%; max-width: 520px; border: 1px solid {LINE}; border-radius: 6px; font-size: 13.5px; margin-top: 4px">'
         + fila("Pago", ok + 'Aprobado por Mercado Pago</span>') + fila("Factura C", f'<span style="display: flex; align-items: center; gap: 4px; color: {INK2}; font-weight: 700; font-size: 12.5px">{icon("pause", 14)}Saliendo: se imprime sola en unos segundos</span>') + fila("Ticket", ok + 'Impreso</span>') + '</div>'
         f'<div style="display: flex; gap: 8px; margin-top: 6px">{btn("Reimprimir el ticket", "sec", "printer")}{btn("Mostrar el QR de la factura", "sec", "qr")}{btn("Ver la venta", "sec")}</div>'
         f'<div style="font-size: 13px; color: {INK2}; margin-top: 6px">Escaneá un producto para empezar la próxima venta.</div>'
         f'<div style="max-width: 720px; text-align: left; margin-top: 8px">{anot("Mismo estado para Point («Entró el pago con tarjeta · Point del mostrador») y transferencia («Entró la transferencia · MP Local»). La factura pasa a «Factura C 0003-00001913 · lista» o, si ARCA tarda, a «En trámite: sale sola cuando ARCA responda». En el visor del cliente: «Pago recibido. ¡Gracias por tu compra!».")}</div></div>')
    return P("Después de cobrar con pago digital", w, caja_body(w, estado="vacio", centro=c, aviso_html=None, total="$0"))


def venta_alt(w):
    a = (f'<div role="status" style="display: flex; align-items: center; gap: 10px; padding: 8px 10px; border: 1px solid {INK}; background: #fff; border-radius: 6px"><span style="display: flex">{icon("keyboard", 18)}</span>'
         f'<span style="flex: 1; font-size: 13px"><b>Estás manteniendo Alt: se ven las teclas.</b> <span style="color: {INK2}">Soltá Alt para volver. Con Alt apretado, las pestañas van del 1 al 5 y el código de cada rápido se escribe y Enter. Otras: {kbd("A")} buscar por código · {kbd("Supr")} quitar uno · {kbd("↑")} {kbd("↓")} renglón · {kbd("F3")} mandar a espera · {kbd("F11")} cancelar · {kbd("G")} cajón</span></span></div>')
    return P("Venta con Alt apretado", w, caja_body(w, cliente="Marta Giménez · debe $18.400", factura=True, alt=True, aviso_html=a))


def sin_turno(w):
    def pend(ic, t, d, a):
        return f'<div style="display: flex; align-items: center; gap: 10px; height: 44px; padding: 0 12px; {ROW}"><span style="color: {INK2}; display: flex">{icon(ic, 17)}</span><span style="flex: 1; min-width: 0"><b style="font-size: 13.5px">{t}</b> <span style="font-size: 12.5px; color: {INK2}">{d}</span></span>{btn(a, "sec", None, 30)}</div>'
    c = (f'<div style="height: 100%; display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 12px; padding: 0 24px">'
         f'<span style="color: {INK2}">{icon("lock", 30)}</span><b style="font-size: 19px">La caja está cerrada</b><span style="font-size: 13.5px; color: {INK2}">Abrí un turno para empezar a vender.</span>'
         f'{btn("Abrir turno", "pri", None, 40, "padding: 0 22px; font-size: 15px")}'
         f'<div style="width: 100%; max-width: 520px; border: 1px solid {LINE}; border-radius: 6px; margin-top: 8px"><div style="height: 30px; display: flex; align-items: center; padding: 0 12px; font-size: 12px; font-weight: 700; color: {INK2}; {ROW}">Quedó pendiente</div>'
         + pend("note", "1 nota del turno anterior.", "«Pedir cambio al banco»", "Ver la nota") + pend("alert", "1 factura sin terminar.", "Se reintenta sola.", "Ir a Facturas")
         + pend("transfer", "2 cobros recibidos sin venta.", "", "Ir a Cobros") + pend("cash", "Pago a Distribuidora Sur.", "Vence mañana · solo el Dueño", "Ver el pago") + '</div>'
         f'<span style="font-size: 12.5px; color: {INK2}">Sin turno igual podés consultar precios, ver ventas, reimprimir y cambiar de usuario.</span></div>')
    return P("Sin turno", w, caja_body(w, estado="sin_turno", centro=c, aviso_html=None, total="$0"))


def errores(w):
    ch = pill("wifi", "Sin internet: QR, tarjeta y facturas esperan", "off") + f'<a href="#" style="display: flex; align-items: center; gap: 5px; color: {AMB}; font-weight: 700; font-size: 13px; white-space: nowrap">{icon("alert", 15)}1 sin facturar</a>'
    a = (f'<div style="display: flex; gap: 6px; align-items: stretch"><div style="flex: 1; min-width: 0">{aviso("err", "No encontramos el código 7791234500012.", "", "Crear producto")}</div>{btn("Ver 2 avisos más", "sec", None, 48)}</div>'
         + f'<div style="height: 6px"></div>' + anot("En la caja se muestra un aviso por vez. Orden: primero lo que frena la venta (código que no existe), después «No se pudo abrir el cajón. Revisá la impresora.» y después «No se imprimió el ticket 1.284. La venta quedó bien guardada.» Los demás esperan en «Ver 2 avisos más»."))
    return P("Errores y sin internet", w, caja_body(w, aviso_html=a, chips=ch if w >= 1300 else pill("wifi", "Sin internet", "off")))


def busqueda(w):
    res = (("Yerba Playadito 1 kg", "Playadito", "$4.650", "12 en stock", True), ("Yerba Playadito 500 g", "Playadito", "$2.500", "30 en stock", False), ("Yerba Taragüí 1 kg", "Taragüí", "$5.100", "8 en stock", False),
           ("Yerba Taragüí 500 g", "Taragüí", "$2.700", "Sin stock", False), ("Yerba Rosamonte 1 kg", "Rosamonte", "$4.900", "15 en stock", False), ("Yerba CBSé Hierbas 500 g", "CBSé", "Sin precio", "4 en stock", False),
           ("Yerba suelta", "Pesable", "$6.800/kg", "", False))
    lst = "".join(f'<div role="option" aria-selected="{"true" if s else "false"}" style="display: flex; align-items: center; gap: 10px; height: 40px; padding: 0 14px; {ROW}; {"background: " + SEL + "; box-shadow: inset 4px 0 0 " + NAVY + "; font-weight: 700" if s else ""}">{chip(rb)}<span style="flex: 1; min-width: 0; white-space: nowrap; overflow: hidden; text-overflow: ellipsis">{n} <span style="color: {INK2}; font-weight: 400; font-size: 12.5px">· {m}</span></span><span style="width: 110px; font-size: 12.5px; font-weight: 400; color: {AMB if "Sin" in st_ else INK2}">{st_}</span><b style="width: 100px; text-align: right; {"color: " + AMB if "Sin" in p else ""}">{p}</b></div>' for (n, m, p, st_, s), rb in zip(res, ["Almacén"] * 6 + ["Verdulería"]))
    enc = '<span style="width: 20px; flex: none"></span><span style="flex: 1">Producto</span><span style="width: 110px; flex: none">Stock</span><span style="width: 100px; flex: none; text-align: right">Precio</span>'
    c = (f'<div role="listbox" aria-label="Resultados" style="position: absolute; inset: 0; background: #fff; display: flex; flex-direction: column">{lst}'
         f'<div style="padding: 8px 14px; font-size: 12.5px; color: {INK2}">Hay más resultados: escribí más para afinar.</div>{SP}'
         f'<div style="display: flex; align-items: center; gap: 14px; padding: 8px 14px; border-top: 1px solid {LINE}; font-size: 12.5px; color: {INK2}"><span>{kbd("↑")} {kbd("↓")} elegir</span><span>{kbd("Enter")} agregar al ticket</span><span>{kbd("Esc")} volver al ticket</span>{SP}<span>El ticket sigue con sus 8 productos.</span></div></div>')
    return P("Búsqueda por nombre", w, caja_body(w, modo="Búsqueda", codigo="yerb", centro=c, aviso_html=None, encabezado=enc))


def cobros_panel(w):
    def cob(m, h, cta, tipo, nuevo=False):
        n = f'<span style="background: {NAVY}; color: #fff; border-radius: 10px; padding: 0 7px; font-size: 11.5px; font-weight: 700">Nuevo</span>' if nuevo else ""
        return (f'<div style="padding: 10px 12px; {ROW}; {"background: " + INFO if nuevo else ""}"><div style="display: flex; align-items: baseline; gap: 8px"><b style="font-size: 17px">{m}</b>{n}{SP}<span style="font-size: 12.5px; color: {INK2}">{h}</span></div>'
                f'<div style="font-size: 12.5px; color: {INK2}; margin: 2px 0 8px">{tipo} · {cta}</div><div style="display: flex; gap: 6px">{btn("Facturar", "sec", None, 30)}{btn("No es venta", "ghost", None, 30)}</div></div>')
    p = (f'<div style="display: flex; align-items: center; gap: 8px; padding: 8px 8px 8px 12px; border-bottom: 1px solid {LINE}"><b style="font-size: 14.5px; white-space: nowrap">Cobros recibidos</b>{SP}{btn("Productos", "sec", "chevron", 30)}</div>'
         f'<div style="padding: 8px 12px; {ROW}">{fchips(["Todas las cuentas", "Local", "Verdulería"] if w >= 1300 else ["Todas", "Local", "Verdulería"], 0)}</div>'
         + cob("$8.500", "10:40", "Mercado Pago · Local", "Transferencia de Juan P.", True) + cob("$12.000", "10:31", "Mercado Pago · Verdulería", "QR", True) + cob("$3.200", "09:58", "Mercado Pago · Local", "Transferencia")
         + f'<div style="padding: 10px 12px; font-size: 12.5px; color: {INK2}">Es plata que entró sin una venta de la caja. El nombre aparece solo si Mercado Pago lo informa.</div>{SP}'
         f'<a href="#" style="padding: 10px 12px; border-top: 1px solid {LINE}; color: {NAVY}; font-weight: 600; font-size: 13px">Ver todos los cobros</a>')
    return P("Cobros recibidos en la caja", w, caja_body(w, panel=p))


# ------------------------------------------------------------------ ventanas: agregar
def pesable(w):
    m = modal("Jamón cocido Paladini", seg(["Por peso", "Por importe"]) +
              f'<div style="display: flex; gap: 12px; align-items: flex-end">{field("Gramos", "285", suffix="g", fid="g")}<div style="flex: 1">{big("$4.246,50", "Importe")}</div></div>'
              + quick_row(["100 g", "250 g", "500 g", "1 kg"])
              + nota("Si elegís por importe, escribís la plata y te mostramos los gramos.") + nota("Errores: «Ese importe da menos de 1 gramo.», «Ese peso es demasiado para una venta.»")
              , SP + btn("Volver", "sec") + btn("Agregar al ticket", "pri", "check"), 420, "$14.900 el kilo")
    return P("Pesable", w, con_modal(w, m))


def importe_libre(w):
    m = modal("Verdulería", f'<div style="display: flex; gap: 12px">{field("Importe", "1.200", suffix="$", fid="i", flex="2")}{field("Cantidad", "1", fid="c")}</div>' + quick_row(["$500", "$1.000", "$2.000"])
              + f'<div style="display: flex; flex-direction: column; gap: 3px">{nota("Así se ve un error:")}{err("Ingresá un importe mayor a $0.")}</div>',
              SP + btn("Volver", "sec") + btn("Agregar al ticket", "pri", "check"), 400, "Importe libre")
    return P("Importe libre", w, con_modal(w, m))


def producto_nuevo(w, dueno=False):
    if dueno:
        precio = (f'<div style="display: flex; gap: 10px; align-items: flex-end">{field("Costo", "820", suffix="$", fid="p1")}<div style="flex: 1.5"><div style="font-size: 12px; font-weight: 600; color: {INK2}; margin-bottom: 4px">IVA del costo</div>{seg(["21 %", "10,5 %", "Sin IVA"], 0)}</div>{field("Margen", "35", suffix="%", fid="p3")}</div>'
                  + f'<div style="display: flex; gap: 12px; align-items: center"><div style="flex: 1">{big("$1.350", "Precio de venta")}</div><div style="flex: 1; font-size: 13px"><b>Ganás $357,80 por unidad</b><br><span style="color: {INK2}; font-size: 12.5px">Pediste 35 %; con el redondeo a $50 queda 36 %. Costo, IVA y margen los ve solo el Dueño.</span></div></div>'
                  + f'<div style="display: flex">{field("Grupo de precio (opcional)", "Galletitas Sonrisas 118 g", fid="pg")}</div>' + aviso("at", "El grupo tiene otro precio: $1.400.", "¿Usar el del grupo?", "Usar $1.400"))
    else:
        precio = (f'<div style="display: flex; gap: 10px; align-items: flex-end">{field("Precio de venta", "1.350", suffix="$", fid="p1")}<span style="flex: 1.4; font-size: 12.5px; color: {INK2}; padding-bottom: 8px">Es el precio final, el que paga el cliente.</span></div>'
                  + aviso("info", "El costo y el margen los completa el Dueño.", "El producto queda marcado para que lo revise."))
    m = modal("Producto nuevo", aviso("ok", "Encontramos datos de este código.", "Revisalos antes de guardar. Fuente: Open Food Facts.")
              + f'<div style="display: flex; gap: 10px">{field("Código", "7791234500012", fid="pc")}{field("Categoría", "Galletitas", fid="pk")}</div>'
              + f'<div style="display: flex">{field("Nombre", "Galletitas Sonrisas frutilla 118 g", fid="pn")}</div>' + precio
              + nota("Otros estados: «Buscando datos del código…», «No encontramos datos: completalos a mano.», «Ese código ya existe.»"),
              f'<span style="font-size: 12.5px; color: {INK2}">Se agrega 1 al ticket.</span>' + SP + btn("Volver", "sec") + btn("Crear y agregar al ticket", "pri", "check"), 560)
    return P("Producto nuevo desde la caja" + (" · Dueño" if dueno else " · Cajero"), w, con_modal(w, m, dueno=dueno))


def producto_nuevo_dueno(w): return producto_nuevo(w, True)


def deshacer(w):
    def op(t, d, on=False):
        dot = f"border: 5px solid {NAVY}" if on else f"border: 1.5px solid {BORDE}"
        return f'<label style="display: flex; align-items: center; gap: 12px; padding: 10px 12px; {ROW}; {"background: " + SEL if on else ""}"><span style="flex: none; width: 16px; height: 16px; border-radius: 50%; {dot}"></span><span style="flex: 1"><b style="display: block; font-size: 14px">{t}</b><span style="display: block; font-size: 12.5px; color: {INK2}">{d}</span></span></label>'
    m = modal("Deshacer la venta 1.283", f'<span style="font-size: 14px">¿Qué pasó? Según lo que elijas, el sistema hace lo que corresponde.</span>'
              + f'<div style="border: 1px solid {LINE}; border-radius: 6px">' + op("El cliente devuelve productos", "Elegís cuáles. Se le devuelve esa plata y, si estaba facturado, sale la nota de crédito sola.", True)
              + op("Hay que anular toda la venta", "Se devuelve todo: $30.632,50. Sale una nota de crédito por cada factura.")
              + op("La plata está bien, hay que corregir la factura", "Se hace una nota de crédito, total o por una parte. No se devuelve plata.") + '</div>'
              + nota("Las tres piden el PIN del Dueño y quedan registradas. Una venta ya devuelta entera no se puede deshacer otra vez."),
              SP + btn("Volver", "sec") + btn("Seguir", "pri"), 560, "Hoy 10:35 · $30.632,50")
    return P("Deshacer una venta", w, con_modal(w, m))


def descuento(w):
    m = modal("Descuento o recargo", seg(["Descuento", "Recargo"]) + f'<div style="display: flex; gap: 12px; align-items: flex-end">{field("Cuánto", "10", fid="d1")}<div style="width: 130px">{seg(["%", "$"], 0, True)}</div></div>'
              + f'<div><div style="font-size: 12px; font-weight: 600; color: {INK2}">Se aplica a</div>{radio("Todo el ticket", True, "· $30.632,50")}{radio("Solo Galletitas Criollitas 3 u.", False, "· $2.350")}</div>'
              + f'<div style="display: flex; gap: 12px; align-items: center"><div style="flex: 1">{big("$27.569,25", "Nuevo total")}</div><span style="flex: 1; font-size: 13px; color: {INK2}">Descuento de $3.063,25</span></div>'
              + pin_row("El descuento pide el PIN del Dueño. El recargo no."),
              SP + btn("Volver", "sec") + btn("Aplicar el descuento", "pri", "check"), 460)
    return P("Descuento o recargo", w, con_modal(w, m))


def sena(w):
    m = modal("Seña o envase", seg(["Recibís la plata", "La devolvés"]) + f'<div style="display: flex">{field("Qué es", "Envase de sifón", fid="s1")}</div>'
              + f'<div style="display: flex; gap: 12px">{field("Importe de cada uno", "1.500", suffix="$", fid="s2", flex="2")}{field("Cantidad", "2", fid="s3")}</div>'
              + nota("Se suma al ticket como un renglón aparte, por $3.000.") + nota("Al devolver la plata se elige el motivo, pide el PIN del Dueño y abre el cajón: «Devolución de envase · −$3.000»."),
              SP + btn("Volver", "sec") + btn("Agregar al ticket", "pri", "check"), 440)
    return P("Seña o envase", w, con_modal(w, m))


def consultor(w):
    m = modal("Consultar precio", f'<label style="height: 40px; border: 2px solid {NAVY}; border-radius: 6px; display: flex; align-items: center; gap: 8px; padding: 0 10px">{icon("barcode", 18, NAVY)}<input aria-label="Código o nombre" value="jamon cocido" style="border: 0; outline: 0; width: 100%; font-size: 15px; font-weight: 600"></label>'
              + f'<div style="display: flex; align-items: center; gap: 8px">{chip("Fiambrería", 20)}<b style="font-size: 17px">Jamón cocido Paladini</b></div>'
              + f'<div style="display: flex; gap: 12px"><div style="flex: 1.3">{big("$14.900 el kilo", "Precio")}</div><div style="flex: 1; border: 1px solid {LINE}; border-radius: 6px; padding: 8px 12px"><div style="font-size: 12px; font-weight: 700; color: {INK2}">Cada 100 g</div><div style="font-size: 24px; font-weight: 800">$1.490</div></div></div>'
              + f'<div style="border: 1px solid {LINE}; border-radius: 6px"><div style="display: flex; height: 34px; align-items: center; padding: 0 12px; {ROW}"><span style="flex: 1">Stock</span><b>Quedan 3,4 kg</b></div>'
              f'<div style="display: flex; height: 34px; align-items: center; gap: 8px; padding: 0 12px; {ROW}"><span style="flex: 1">Oferta vigente</span><b>Con 100 g de queso cremoso: $300 menos</b></div>'
              f'<div style="display: flex; height: 34px; align-items: center; gap: 8px; padding: 0 12px"><span style="flex: 1">Grupo de precio</span><b>No tiene</b></div></div>'
              + nota("El lector llena el campo. Con varios resultados se muestra la lista para elegir. Si no existe: «No encontramos ese producto.»"),
              SP + btn("Cerrar", "sec") + btn("Agregar al ticket", "pri", "plus"), 520)
    return P("Consultor de precios", w, con_modal(w, m))


# ------------------------------------------------------------------ ventanas: ticket y gente
def espera(w):
    def t(h, cli, n, det, tot):
        return (f'<div style="display: flex; align-items: center; gap: 12px; padding: 10px 12px; {ROW}"><span style="flex: 1; min-width: 0"><b style="display: block">{h} · {cli}</b><span style="display: block; font-size: 12.5px; color: {INK2}">{n} · {det}</span></span>'
                f'<span style="display: flex; align-items: center; gap: 5px; margin-right: 18px">{NUEVO}{btn("Descartar", "danger", None, 32)}</span><b style="font-size: 16px; width: 80px; text-align: right">{tot}</b>{btn("Retomar", "sec", None, 32)}</div>')
    m = modal("Tickets en espera", f'<div style="border: 1px solid {LINE}; border-radius: 6px">' + t("10:12", "Marta Giménez", "4 artículos", "Yerba, Leche y 2 más", "$12.300") + t("10:27", "Sin cliente", "2 artículos", "Pan francés y Queso cremoso", "$5.840") + '</div>'
              + nota("Al retomar uno, el ticket que tenés abierto pasa a espera solo.") + nota("Descartar deja el aviso «Descartaste el ticket de las 10:27 ($5.840). Deshacer» hasta el próximo producto. Vacío: «No hay tickets en espera.»"),
              SP + btn("Cerrar", "sec") + btn("Guardar el ticket actual en espera", "pri", "pause"), 680, "2 guardados")
    return P("Tickets en espera", w, con_modal(w, m))


def cliente(w):
    def c(n, lim, est, kind, sel=False):
        col = {"ok": GREEN, "at": AMB, "err": RED}[kind]
        ic = {"ok": "check", "at": "alert", "err": "alert"}[kind]
        return (f'<div role="option" aria-selected="{"true" if sel else "false"}" style="display: flex; align-items: center; gap: 10px; height: 46px; padding: 0 12px; {ROW}; {"background: " + SEL + "; box-shadow: inset 4px 0 0 " + NAVY + "" if sel else ""}"><span style="flex: 1; min-width: 0"><b style="display: block">{n}</b><span style="display: block; font-size: 12px; color: {INK2}">Límite {lim}</span></span>'
                f'<span style="display: flex; align-items: center; gap: 4px; color: {col}; font-weight: 700; font-size: 12.5px; white-space: nowrap">{icon(ic, 14)}{est}</span></div>')
    m = modal("Cliente de la venta", f'<label style="height: 38px; border: 2px solid {NAVY}; border-radius: 6px; display: flex; align-items: center; gap: 8px; padding: 0 10px">{icon("search", 16, NAVY)}<input aria-label="Buscar cliente" value="mar" style="border: 0; outline: 0; width: 100%; font-weight: 600"></label>'
              + f'<div role="listbox" style="border: 1px solid {LINE}; border-radius: 6px">' + c("Marta Giménez", "$40.000", "Debe $18.400 · $6.200 vencido", "err", True) + c("Mario Kiosco La Esquina", "$80.000", "Debe $42.150", "at") + c("María Sosa", "$20.000", "Al día", "ok") + '</div>'
              + aviso("at", "Marta tiene $6.200 vencidos desde el 02/12.", "Podés venderle igual.")
              + f'<div style="border: 1px dashed {BORDE}; border-radius: 6px; padding: 10px 12px; display: flex; gap: 10px; align-items: flex-end">{field("Cliente nuevo: nombre", "", fid="cn", flex="2")}{field("Teléfono", "", fid="ct")}{btn("Crear y asignar", "sec", "plus", 34)}</div>',
              btn("Vender sin cliente", "ghost") + SP + btn("Volver", "sec") + btn("Asignar a Marta Giménez", "pri", "check"), 600)
    return P("Cliente de la venta", w, con_modal(w, m))


def cancelar(w):
    m = modal("Cancelar el ticket", f'<span style="font-size: 14px">Se borran los <b>11 artículos ($30.632,50)</b>. No se puede deshacer.</span>'
              f'<div><div style="font-size: 12px; font-weight: 600; color: {INK2}">¿Por qué?</div>{radio("El cliente no lo lleva")}{radio("Error de carga")}{radio("Otro")}</div>'
              + nota("Elegí el motivo para poder cancelar: queda registrado. Si el ticket ya tiene un pago cargado, primero hay que quitarlo."),
              SP + btn("Seguir vendiendo", "sec") + btn("Cancelar el ticket", "danger", None, 36, "opacity: .45"), 420)
    return P("Cancelar ticket", w, con_modal(w, m))


def notas(w):
    def n(t, q, hecha=False):
        b = (f'<span style="flex: none; width: 16px; height: 16px; border-radius: 3px; background: {NAVY}; display: flex; align-items: center; justify-content: center">{icon("check", 12, "#fff", 3)}</span>' if hecha else f'<span style="flex: none; width: 16px; height: 16px; border-radius: 3px; border: 1.5px solid {BORDE}"></span>')
        return f'<label style="display: flex; align-items: center; gap: 10px; min-height: 44px; padding: 4px 12px; {ROW}">{b}<span style="flex: 1"><span style="display: block; {"color: " + INK2 + "; text-decoration: line-through" if hecha else "font-weight: 600"}">{t}</span><span style="display: block; font-size: 12px; color: {INK2}">{q}</span></span></label>'
    m = modal("Notas del turno", f'<div style="display: flex; gap: 8px; align-items: flex-end">{field("Nota nueva (hasta 200 letras)", "", fid="nn")}{btn("Agregar", "pri", "plus", 34)}</div>'
              + f'<div style="border: 1px solid {LINE}; border-radius: 6px">' + n("Pedir cambio al banco: faltan billetes de $1.000", "Ana · hoy 08:10") + n("Guardarle 2 kg de milanesas a Jorge Sosa", "Dueño · ayer 19:40", True) + n("Llamar al de la heladera", "Dueño · ayer 12:05", True) + '</div>'
              + nota("Las ve quien abra la caja. Vacío: «No hay notas pendientes.»"), SP + btn("Cerrar", "sec"), 520, "1 pendiente")
    return P("Notas del turno", w, con_modal(w, m))


def operador(w):
    def u(n, rol, est, sel=False, off=False):
        return f'<div role="option" style="display: flex; align-items: center; gap: 10px; height: 44px; padding: 0 12px; {ROW}; {"background: " + SEL + "; box-shadow: inset 4px 0 0 " + NAVY + "" if sel else ""}; {"color: " + INK2 if off else ""}">{icon("user", 17)}<b style="flex: 1">{n} <span style="font-weight: 400; color: {INK2}">· {rol}</span></b><span style="font-size: 12.5px; color: {INK2}">{est}</span></div>'
    m = modal("Cambiar de usuario", f'<div role="listbox" style="border: 1px solid {LINE}; border-radius: 6px">' + u("Ana", "Cajero", "Operando ahora") + u("Carlos", "Dueño", "", True) + u("Lucía", "Cajero", "Bloqueada hasta las 11:05", off=True) + '</div>'
              + pin_row("PIN de Carlos. Enter confirma.") + f'<div>{err("PIN incorrecto. Te quedan 2 intentos.")}</div>', SP + btn("Volver", "sec") + btn("Entrar como Carlos", "pri"), 440)
    return P("Cambiar de usuario", w, con_modal(w, m))


def ayuda(w):
    def col(t, ks):
        r = "".join(f'<div style="display: flex; align-items: center; gap: 8px; height: 27px"><span style="flex: 1; font-size: 13px; {"color: " + INK2 if off else ""}">{n}{" · apagada" if off else ""}</span>{kbd(k)}</div>' for n, k, off in ks)
        return f'<div style="flex: 1; min-width: 0"><h2 style="margin: 0 0 4px; height: 24px; border-bottom: 1px solid {LINE}; color: {NAVY}; font-size: 12.5px; font-weight: 700; display: flex; align-items: center">{t}</h2>{r}</div>'
    m = modal("Teclas", f'<label style="height: 36px; border: 1px solid {BORDE}; border-radius: 6px; display: flex; align-items: center; gap: 8px; padding: 0 10px">{icon("search", 15, INK2)}<input aria-label="Buscar una tecla" placeholder="Buscá qué querés hacer: «retiro», «factura»…" style="border: 0; outline: 0; width: 100%"></label>' + '<div style="display: flex; gap: 16px">'
              + col("Vender", [("Cobrar", "Espacio", 0), ("Buscar por código", "A", 0), ("Buscar por nombre", "M", 0), ("Buscar por referencia", "B", 0), ("Consultar precio", "V", 0), ("Varios iguales", "N *", 0), ("Quitar uno", "Supr", 0), ("Renglón arriba o abajo", "↑ ↓", 0), ("Stock", "Alt+S", 1)])
              + col("Ticket", [("Cliente", "W", 0), ("Descuento", "D", 0), ("Recargo", "E", 0), ("Factura en efectivo", "C", 0), ("Mandar a espera", "F3", 0), ("Ver en espera", "Q", 0), ("Cancelar ticket", "F11", 0), ("Reimprimir último", "Alt+P", 0), ("Cobrar una cuenta", "Alt+W", 0)])
              + col("Caja y turno", [("Abrir turno", "F", 0), ("Retiro", "R", 0), ("Ingreso", "Alt+I", 0), ("Pago a proveedor", "Y", 0), ("Abrir cajón", "G", 0), ("Contar la caja", "F2", 0), ("Cierre X", "X", 0), ("Cierre Z", "Z", 0), ("Reimprimir cierres", "F6", 0), ("Cambiar de usuario", "U", 0)])
              + col("Al cobrar", [("Billete de $1.000", "F5", 0), ("Billete de $2.000", "F6", 0), ("Billete de $10.000", "F7", 0), ("Billete de $20.000", "F8", 0), ("Pago justo", "J", 0), ("Confirmar e imprimir", "P", 0), ("Pasar de un medio a otro", "Tab", 0), ("Confirmar", "Enter", 0), ("Volver", "Esc", 0)])
              + col("Ir a", [("Ventas", "Alt+T", 0), ("Etiquetas", "Alt+E", 0), ("Informes", "Alt+Z", 0), ("Pestañas de rápidos", "Alt+1…5", 0), ("Volver", "Alt+V", 0), ("Esta ayuda", "H", 0)]) + '</div>'
              + nota("Las letras solas funcionan en Modo Escaneo; mientras buscás o hay una ventana abierta, escriben. Las apagadas son funciones que hoy no están prendidas.") + nota("Devolver una venta, seña o envase y la nota del ticket no tienen tecla propia: están en el botón Más. Las teclas se cambian en Configuración, y esta lista se arma sola con lo que esté guardado ahí."), SP + btn("Cerrar", "pri"), 1140)
    return P("Teclas", w, con_modal(w, m))


def menu_mas(w):
    def mi(t, ic=None, nuevo=False):
        return f'<a href="#" role="menuitem" style="display: flex; align-items: center; gap: 8px; height: 34px; padding: 0 12px; text-decoration: none; color: {INK}; font-size: 13.5px">{icon(ic, 16) if ic else ""}{t}{SP}{NUEVO if nuevo else ""}</a>'
    sep = f'<div style="height: 1px; background: {LINE}; margin: 4px 0"></div>'
    def gr(t):
        return f'<div style="height: 24px; display: flex; align-items: center; padding: 0 12px; font-size: 12px; font-weight: 700; color: {INK2}">{t}</div>'
    menu = (f'<div role="menu" aria-label="Más" style="position: absolute; left: {448 if w >= 1300 else 424}px; bottom: 150px; width: 250px; background: #fff; border: 1px solid {BORDE}; border-radius: 6px; padding: 4px 0">'
            + gr("Este ticket") + mi("Seña o envase", "tag") + mi("Nota en el ticket", "note", True) + sep + gr("Ventas hechas") + mi("Ver ventas", "search") + mi("Devolver una venta", "transfer") + mi("Reimprimir el último ticket", "printer") + sep + mi("Cobrar una cuenta", "book") + sep
            + f'<a href="#" role="menuitem" style="display: flex; align-items: center; gap: 8px; height: 34px; padding: 0 12px; text-decoration: none; color: {RED}; font-size: 13.5px">{icon("x", 16)}Cancelar el ticket</a></div>')
    menu2 = (f'<div role="menu" aria-label="Caja y turno" style="position: absolute; right: 16px; top: 48px; width: 240px; background: #fff; border: 1px solid {BORDE}; border-radius: 6px; padding: 4px 0">'
             + gr("Movimientos") + mi("Retiro de efectivo", "minus") + mi("Ingreso de efectivo", "plus") + mi("Pago a proveedor", "transfer") + mi("Abrir el cajón", "drawer") + sep + gr("Cierres") + mi("Contar la caja", "cash") + mi("Cómo va el turno (Cierre X)", "book") + mi("Cerrar el turno (Cierre Z)", "lock") + mi("Reimprimir cierres", "printer") + sep + mi("Cómo está el sistema", "info") + mi("Cambiar de usuario", "user") + '</div>')
    return P("Menús «Más» y «Caja y turno»", w, f'<div style="flex: 1; min-width: 0; display: flex; position: relative">{caja_body(w, modo="Ventana")}{menu}{menu2}</div>')


# ------------------------------------------------------------------ ventas hechas
def ventas(w):
    wide = w >= 1300
    vs = (("1.284", "10:42", "Efectivo", "$30.632,50", ("ok", "Sin factura"), False), ("1.283", "10:35", "Efectivo + Transferencia · Marta Giménez", "$30.632,50", ("ok", "Facturada"), True), ("1.282", "10:20", "QR", "$8.900", ("at", "En trámite"), False),
          ("1.281", "10:02", "Tarjeta", "$15.300", ("err", "Rechazada"), False), ("1.280", "09:47", "Fiado", "$6.200", ("ok", "Sin factura"), False), ("1.279", "09:30", "Efectivo", "$2.350", ("ok", "Devuelta"), False), ("1.278", "09:12", "Transferencia", "$11.000", ("ok", "Facturada"), False))
    def est(k, t):
        c = {"ok": GREEN if t == "Facturada" else INK2, "at": AMB, "err": RED}[k]
        i = icon("check", 13) if t == "Facturada" else (icon("alert", 13) if k != "ok" else "")
        return f'<span style="display: flex; align-items: center; gap: 3px; color: {c}; font-weight: 600; font-size: 12.5px; white-space: nowrap">{i}{t}</span>'
    rows = "".join(f'<div role="row" style="display: flex; align-items: center; gap: 8px; height: 36px; padding: 0 12px; {ROW}; {"background: " + SEL + "; box-shadow: inset 4px 0 0 " + NAVY + "; font-weight: 700" if s else ""}"><span style="width: 44px">{n}</span><span style="width: 42px; color: {INK2}; font-weight: 400">{h}</span><span style="flex: 1; min-width: 0; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; font-size: 13px">{m}</span><b style="width: 100px; text-align: right">{t}</b><span style="width: 120px">{est(*e)}</span></div>' for n, h, m, t, e, s in vs)
    lista = (f'<div style="flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 10px"><div style="display: flex; gap: 8px"><label style="flex: 1; height: 34px; border: 1px solid {BORDE}; border-radius: 6px; display: flex; align-items: center; gap: 8px; padding: 0 10px">{icon("search", 15, INK2)}<input aria-label="Buscar venta" placeholder="Número o importe" style="border: 0; outline: 0; width: 100%"></label>{btn("Hoy", "sec", "down", 34)}</div>'
             f'<div style="display: flex; gap: 6px; align-items: center">{btn("Cualquier medio", "sec", "down", 30)}{btn("Cualquier cliente", "sec", "down", 30)}{NUEVO}</div>'
             f'<div role="table" aria-label="Ventas" style="flex: 1; border: 1px solid {LINE}; border-radius: 6px; overflow: hidden"><div role="row" style="display: flex; gap: 8px; height: 26px; align-items: center; padding: 0 12px; background: {NAVY}; color: #fff; font-size: 11.5px; font-weight: 700"><span style="width: 44px">N.º</span><span style="width: 42px">Hora</span><span style="flex: 1">Medio</span><span style="width: 100px; text-align: right">Total</span><span style="width: 120px">Factura</span></div>{rows}'
             f'<div style="padding: 8px 12px; font-size: 12.5px; color: {INK2}">Se muestran hasta 200. Para ver más, achicá el período.</div></div></div>')
    its = "".join(f'<div style="display: flex; gap: 8px; height: 26px; align-items: center; font-size: 13px; {ROW}"><span style="width: 62px; text-align: right; font-weight: 700">{c}</span><span style="flex: 1; min-width: 0; white-space: nowrap; overflow: hidden; text-overflow: ellipsis">{d}</span><b>{imp}</b></div>' for c, d, det, imp, r in TICKET)
    comp = (f'<div style="border: 1px solid {LINE}; border-radius: 6px"><div style="display: flex; align-items: center; gap: 8px; padding: 8px 12px; {ROW}"><span style="flex: 1; min-width: 0"><b>Factura C 0003-00001842</b> <span style="font-size: 12.5px; color: {INK2}">· {TRANSF} · transferencia</span></span>{est("ok", "Facturada")}</div>'
            f'<div style="display: flex; gap: 6px; padding: 8px 12px; flex-wrap: wrap">{btn("Imprimir", "sec", "printer", 30)}{btn("Mandar por WhatsApp", "sec", None, 30)}{btn("Mostrar el QR", "sec", None, 30)}{btn("No la quiere", "ghost", None, 30)}</div></div>')
    det = (f'<div style="flex: none; width: 640px; display: flex; flex-direction: column; gap: 8px"><div style="display: flex; align-items: baseline; gap: 10px"><b style="font-size: 17px">Venta 1.283</b><span style="font-size: 12.5px; color: {INK2}">Hoy 10:35 · Ana · Consumidor final</span></div>'
           f'<div>{its}</div><div style="display: flex; gap: 16px; font-size: 13px"><span>Efectivo <b>{EFECTIVO}</b></span><span>Transferencia <b>{TRANSF}</b></span>{SP}<span>Total <b style="font-size: 16px">{TOTAL}</b></span></div>{comp}'
           + nota("Otros estados de la factura: «En trámite» (se reintenta sola), «Con error» y «Rechazada» (se resuelven en Facturas). Sin teléfono del cliente, WhatsApp lo pide. «Deshacer esta venta…» pregunta qué pasó: devolver productos, anular todo o corregir la factura.") + '</div>')
    m = modal("Ventas", f'<div style="display: flex; gap: 16px; min-height: 0; flex: 1">{lista}{det}</div>', btn("Reimprimir el ticket", "sec", "printer") + btn("Mandar el ticket por WhatsApp", "sec") + SP + btn("Deshacer esta venta…", "danger") + btn("Cerrar", "pri"), w - 48)
    return P("Ventas", w, con_modal(w, m))


def devolucion(w):
    def l(c, d, imp, dev, on=True):
        return (f'<div style="display: flex; align-items: center; gap: 10px; height: 38px; padding: 0 12px; {ROW}; {"" if on else "color: " + INK2}"><span style="flex: 1; min-width: 0; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; {"font-weight: 600" if on else ""}">{d}</span><span style="font-size: 12.5px; color: {INK2}; white-space: nowrap">compró {c}</span>'
                f'<span style="display: flex; align-items: center; gap: 4px">{ibtn("Devolver uno menos", "minus")}<b style="width: 28px; text-align: center">{dev}</b>{ibtn("Devolver uno más", "plus")}</span><b style="width: 80px; text-align: right">{imp}</b></div>')
    m = modal("Devolver productos de la venta 1.283", f'<div style="display: flex; gap: 16px"><div style="flex: 1.4; min-width: 0; display: flex; flex-direction: column; gap: 10px"><div style="border: 1px solid {LINE}; border-radius: 6px">'
              + l("3", "Leche La Serenísima 1 L", "$3.700", "2") + l("1", "Pan lactal Fargo blanco", "$3.200", "1") + l("2", "Coca-Cola 2,25 L", "$0", "0", False) + l("1", "Yerba Playadito 1 kg", "$0", "0", False) + '</div>'
              f'<div><div style="font-size: 12px; font-weight: 600; color: {INK2}">Motivo</div><div style="display: flex; gap: 16px">{radio("Vencido o en mal estado")}{radio("Se equivocó")}{radio("Otro")}</div></div>{pin_row()}{nota("Falta elegir el motivo para poder devolver.")}</div>'
              f'<div style="flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 10px"><div style="border: 1px solid {LINE}; border-radius: 6px; padding: 8px 12px"><div style="font-size: 12px; font-weight: 700; color: {INK2}">Se devuelve</div><div style="font-size: 30px; font-weight: 900; letter-spacing: -0.03em; line-height: 1.1">$6.900</div></div>'
              f'<div style="border: 1px solid {LINE}; border-radius: 6px; font-size: 13.5px"><div style="display: flex; height: 36px; align-items: center; padding: 0 12px; {ROW}"><span style="flex: 1">Devolvele en efectivo</span><b>$6.900</b></div><div style="display: flex; height: 36px; align-items: center; padding: 0 12px"><span style="flex: 1">Por transferencia</span><b>$0</b></div></div>'
              + aviso("info", "No sale nota de crédito.", "Lo devuelto se pagó en efectivo y esa parte no se facturó.")
              + nota("Si toca una parte facturada: «Sale la Nota de Crédito C por $X». No se puede devolver con la factura en trámite, rechazada o con otra nota pendiente.") + '</div></div>',
              SP + btn("Volver", "sec") + btn("Devolver $6.900", "danger", None, 36, "opacity: .45"), min(w - 80, 900))
    return P("Devolución", w, con_modal(w, m))


def visor(w):
    its = "".join(f'<div style="display: flex; align-items: baseline; gap: 14px; height: 50px; border-bottom: 1px solid #2B4A78; font-size: 21px"><span style="width: 110px; text-align: right; color: #D7E0EE">{c}</span><span style="flex: 1; min-width: 0; white-space: nowrap; overflow: hidden; text-overflow: ellipsis">{d}</span><b>{imp}</b></div>' for c, d, det, imp, r in TICKET[-6:])
    body = (f'<div style="flex: 1; min-width: 0; background: {NAVY}; color: #fff; display: flex; flex-direction: column; padding: 28px 40px"><div style="display: flex; align-items: baseline"><b style="font-size: 26px">El Molino</b>{SP}<span style="font-size: 16px; color: #D7E0EE">Tu compra · 11 artículos</span></div>'
            f'<div style="flex: 1; min-height: 0; margin-top: 18px"><div style="height: 34px; font-size: 16px; color: #D7E0EE; border-bottom: 1px solid #2B4A78">… y 5 productos más arriba</div>{its}</div>'
            f'<div style="background: {YEL}; color: {NAVY2}; border-radius: 10px; padding: 16px 24px; display: flex; align-items: center"><span style="font-size: 24px; font-weight: 800">Total</span>{SP}<span style="font-size: 76px; font-weight: 900; letter-spacing: -0.03em; line-height: 1">{TOTAL}</span></div>'
            f'<div style="margin-top: 12px; font-size: 13.5px; font-style: italic; color: #E3D4F7; border-left: 3px dotted #E3D4F7; padding-left: 8px"><b style="font-style: normal">Nota de diseño · no va en la pantalla.</b> Otros momentos: «¡Bienvenido!» sin venta · «Escaneá el QR de la caja · {TRANSF}» al cobrar con QR · «Pago recibido. ¡Gracias por tu compra!» cuando entra un pago digital · el QR de la factura (lámina de al lado) · «Reconectando…»</div></div>')
    return page(f"Caja · Visor del cliente · {w}", w, body, NAVY, "#fff", h=864, zoom=1.25)


def visor_qr(w):
    import random
    r = random.Random(7); n = 29
    def finder(x, y): return (x < 7 and y < 7) or (x >= n - 7 and y < 7) or (x < 7 and y >= n - 7)
    def fon(x, y):
        fx, fy = (x if x < 7 else x - (n - 7)), (y if y < 7 else y - (n - 7))
        return fx in (0, 6) or fy in (0, 6) or (2 <= fx <= 4 and 2 <= fy <= 4)
    cells = "".join(f'<rect x="{x}" y="{y}" width="1" height="1"/>' for y in range(n) for x in range(n) if (fon(x, y) if finder(x, y) else r.random() < .48))
    qr = f'<svg role="img" aria-label="QR de la factura" viewBox="-2 -2 {n + 4} {n + 4}" width="330" height="330" style="background: #fff; border-radius: 10px" fill="#14202E" shape-rendering="crispEdges">{cells}</svg>'
    body = (f'<div style="flex: 1; min-width: 0; background: {NAVY}; color: #fff; display: flex; flex-direction: column; padding: 28px 40px"><div style="display: flex; align-items: baseline"><b style="font-size: 26px">El Molino</b>{SP}<span style="font-size: 16px; color: #D7E0EE">¡Gracias por tu compra!</span></div>'
            f'<div style="flex: 1; min-height: 0; display: flex; align-items: center; justify-content: center; gap: 56px">{qr}<div style="max-width: 520px"><div style="font-size: 40px; font-weight: 900; line-height: 1.1">Escaneá para llevarte tu factura</div><div style="margin-top: 14px; font-size: 20px; color: #D7E0EE">Factura C 0003-00001912 · {TRANSF}</div><div style="margin-top: 6px; font-size: 16px; color: #D7E0EE">Abrí la cámara del celular y apuntá al código.</div></div></div>'
            f'<div style="font-size: 13.5px; font-style: italic; color: #E3D4F7; border-left: 3px dotted #E3D4F7; padding-left: 8px"><b style="font-style: normal">Nota de diseño · no va en la pantalla.</b> Aparece cuando en la caja elegís «Mostrar el QR» en vez de imprimir la factura, y queda anotada como entregada en digital. Se va con la venta siguiente.</div></div>')
    return page(f"Caja · Visor con la factura · {w}", w, body, NAVY, "#fff", h=864, zoom=1.25)


GRUPOS = [
    ("Venta y sus estados", [("Venta", venta, (1536, 1366, 1024)), ("Quitar-renglon", quitado, (1536,)), ("Venta-con-Alt", venta_alt, (1536,)), ("Despues-de-cobrar", vacio, (1536,)), ("Despues-de-cobrar-digital", vacio_digital, (1536,)), ("Sin-turno", sin_turno, (1536,)), ("Errores", errores, (1536,)), ("Busqueda", busqueda, (1536,)), ("Cobros-recibidos", cobros_panel, (1536,))]),
    ("Agregar al ticket", [("Pesable", pesable, (1536,)), ("Importe-libre", importe_libre, (1536,)), ("Producto-nuevo", producto_nuevo, (1536,)), ("Producto-nuevo-Dueno", producto_nuevo_dueno, (1536,)), ("Consultor", consultor, (1536,)), ("Descuento", descuento, (1536,)), ("Sena-o-envase", sena, (1536,))]),
    ("Ticket, cliente y turno", [("En-espera", espera, (1536,)), ("Cliente", cliente, (1536,)), ("Cancelar", cancelar, (1536,)), ("Notas", notas, (1536,)), ("Usuario", operador, (1536,)), ("Teclas", ayuda, (1536,)), ("Menus", menu_mas, (1536,))]),
    ("Ventas hechas y visor", [("Ventas", ventas, (1536,)), ("Deshacer-venta", deshacer, (1536,)), ("Devolucion", devolucion, (1536,)), ("Visor", visor, (1536,)), ("Visor-factura", visor_qr, (1536,))]),
]
