"""Dirección A · «Etiqueta»: envases de almacén. Riel azul, bandas planas de color,
el total como banda amarilla de etiqueta y cada rubro con su color y su letra."""
from common import *

NAVY, NAVY2 = "#13315C", "#0E2647"
BG, SURF, LINE = "#EEF1F5", "#FFFFFF", "#D3DAE3"
INK, INK2 = "#14202E", "#4A5766"
YEL, YEL2 = "#FFC627", "#FFF3C7"
RED, GREEN = "#B3261E", "#1B6E3C"
RUB = {"Almacén": "#1E5AA8", "Verdulería": "#00707A", "Fiambrería": "#7B2D8E", "Panadería": "#6D4C2F"}
NAME = "Dirección"
IDEA = "dirección elegida: azul y amarillo, sobre las tres pantallas de prueba"


def chip(rubro, size=20):
    return (f'<span title="{rubro}" style="flex: none; width: {size}px; height: {size}px; border-radius: 4px; background: {RUB[rubro]}; '
            f'color: #fff; font-size: {size*0.55:.0f}px; font-weight: 800; display: flex; align-items: center; justify-content: center">{rubro[0]}</span>')


def btn(text, kind="sec", ic=None, h=36, extra=""):
    st = {
        "pri": f"background: {NAVY}; color: #fff; border: 1px solid {NAVY}",
        "sec": f"background: {SURF}; color: {INK}; border: 1px solid #8793A3",
        "yel": f"background: {YEL}; color: {NAVY2}; border: 1px solid #D9A400",
        "ghost": f"background: transparent; color: {NAVY}; border: 1px solid transparent",
        "danger": f"background: {SURF}; color: {RED}; border: 1px solid #D9A19C",
    }[kind]
    i = icon(ic, 16) if ic else ""
    return (f'<button type="button" style="height: {h}px; padding: 0 12px; border-radius: 6px; font-weight: 600; font-size: 13.5px; '
            f'display: flex; align-items: center; gap: 6px; white-space: nowrap; {st}; {extra}">{i}{text}</button>')


def field(label, value, flex="1", suffix="", w=None, fid="f"):
    wst = f"width: {w}px; flex: none" if w else f"flex: {flex} 1 0; min-width: 0"
    suf = f'<span style="color: {INK2}; font-size: 12.5px; white-space: nowrap">{suffix}</span>' if suffix else ""
    return (f'<label style="{wst}; display: flex; flex-direction: column; gap: 3px"><span style="font-size: 12px; font-weight: 600; color: {INK2}; white-space: nowrap; overflow: hidden; text-overflow: ellipsis">{label}</span>'
            f'<span style="height: 34px; border: 1px solid #8793A3; border-radius: 6px; background: {SURF}; display: flex; align-items: center; gap: 6px; padding: 0 10px">'
            f'<input id="{fid}" value="{value}" style="border: 0; outline: 0; background: transparent; width: 100%; min-width: 0; font-weight: 500">{suf}</span></label>')


CAJERO_VE = ("Caja", "Productos", "Etiquetas", "Clientes", "Cobros", "Facturas", "Informes")


def rail(active, w=1366, dueno=False):
    rw = 148 if w >= 1300 else 124
    items = ""
    todo = ("Caja", "Hoy", "-", "Productos", "Ofertas", "Etiquetas", "-", "Clientes", "Compras", "-", "Cobros", "Facturas", "Informes", "-", "Asistente", "Configuración")
    if not dueno and active in CAJERO_VE:
        todo = ("Caja", "-", "Productos", "Etiquetas", "Clientes", "-", "Cobros", "Facturas", "Informes")
    for n in todo:
        if n == "-":
            items += '<div style="height: 1px; background: #2B4A78; margin: 5px 12px"></div>'
            continue
        on = n == active
        st = (f"background: {YEL}; color: {NAVY2}; font-weight: 700" if on else "color: #D7E0EE; font-weight: 500")
        items += (f'<a href="#" style="display: flex; align-items: center; height: 32px; padding: 0 12px; border-radius: 5px; text-decoration: none; font-size: 13.5px; {st}">{n}</a>')
    return (f'<nav aria-label="Principal" style="flex: none; width: {rw}px; background: {NAVY}; display: flex; flex-direction: column; padding: 12px 8px; gap: 2px">'
            f'<div style="color: #fff; font-weight: 800; font-size: 17px; letter-spacing: -0.01em; padding: 2px 12px 12px">El Molino</div>{items}'
            f'<div style="margin-top: auto; border-top: 1px solid #2B4A78; padding: 10px 12px 2px; color: #D7E0EE; font-size: 12.5px; line-height: 1.4">'
            f'<div style="font-weight: 700; color: #fff">Ana · Cajero</div>Turno desde las 08:02</div></nav>')


def header(title, right):
    return (f'<header style="flex: none; height: 52px; background: {SURF}; border-bottom: 1px solid {LINE}; display: flex; align-items: center; gap: 12px; padding: 0 16px">'
            f'<h1 style="margin: 0; font-size: 19px; font-weight: 800; letter-spacing: -0.01em">{title}</h1>{right}</header>')


def caja(w):
    wide = w >= 1300
    pw = 480 if wide else 292
    cols = 3 if wide else 2
    rows = ""
    for i, (c, d, det, imp, r) in enumerate(TICKET):
        last = i == len(TICKET) - 1
        bg = f"background: #E3ECF8; box-shadow: inset 4px 0 0 {NAVY}" if last else ""
        fw = "700" if last else "500"
        ctl = (f'<span style="display: flex; gap: 4px">'
               f'<button type="button" aria-label="Quitar uno" style="width: 26px; height: 26px; border-radius: 5px; border: 1px solid #8793A3; background: #fff; display: flex; align-items: center; justify-content: center">{icon("minus", 14)}</button>'
               f'<button type="button" aria-label="Sumar uno" style="width: 26px; height: 26px; border-radius: 5px; border: 1px solid #8793A3; background: #fff; display: flex; align-items: center; justify-content: center">{icon("plus", 14)}</button></span>') if last else ""
        rows += (f'<div role="row" style="display: flex; align-items: center; gap: 10px; height: 38px; padding: 0 14px; border-bottom: 1px solid #E6EAF0; {bg}">'
                 f'{chip(r)}<span style="width: 68px; flex: none; font-weight: 700; text-align: right">{c}</span>'
                 f'<span style="flex: 1; min-width: 0; font-weight: {fw}; white-space: nowrap; overflow: hidden; text-overflow: ellipsis">{d}</span>'
                 f'{ctl}<span style="width: 118px; flex: none; color: {INK2}; font-size: 12.5px; text-align: right; white-space: nowrap">{det}</span>'
                 f'<span style="width: 92px; flex: none; text-align: right; font-weight: 700">{imp}</span></div>')
    quick = ""
    for n, p, r, cod in RAPIDOS[: (18 if wide else 16)]:
        quick += (f'<button type="button" style="height: 62px; border: 1px solid {LINE}; border-radius: 6px; background: #fff; text-align: left; padding: 6px; display: flex; gap: 6px; align-items: flex-start">'
                  f'{chip(r, 18)}<span style="flex: 1; min-width: 0; height: 100%; display: flex; flex-direction: column; justify-content: space-between"><span style="font-weight: 600; font-size: 13px; line-height: 1.2">{n}</span>'
                  f'<span style="display: flex; align-items: baseline; gap: 6px"><b style="font-size: 12.5px; color: {NAVY}; white-space: nowrap">{p}</b><span style="flex: 1"></span><span style="font-size: 11px; color: {INK2}; white-space: nowrap">{cod.replace("PLU ", "")}</span></span></span></button>')
    tabs = ""
    for i, t in enumerate(TABS):
        st = f"background: {NAVY}; color: #fff" if i == 0 else f"color: {INK2}"
        tabs += f'<button type="button" role="tab" style="height: 30px; padding: 0 9px; border: 0; border-radius: 5px; font-size: 12.5px; font-weight: 600; white-space: nowrap; background: transparent; {st}">{t}</button>'
    head_r = (f'<span style="display: flex; align-items: center; gap: 6px; height: 28px; padding: 0 10px; border-radius: 14px; background: #E3ECF8; color: {NAVY}; font-weight: 700; font-size: 12.5px">{icon("barcode", 15)}Modo Escaneo</span>'
              f'<span style="flex: 1"></span><a href="#" style="display: flex; align-items: center; gap: 5px; color: #8A4B00; font-weight: 700; font-size: 13px; white-space: nowrap">{icon("alert", 15)}1 sin facturar</a>'
              f'{btn("Notas · 1", "ghost", "note", 32)}{btn("Teclas", "ghost", "keyboard", 32)}{btn("Caja y turno", "sec", "down", 32)}')
    body = f"""{rail("Caja", w)}
<div style="flex: 1; min-width: 0; display: flex; flex-direction: column">
{header("Caja", head_r)}
<div style="flex: 1; min-height: 0; display: flex; gap: 12px; padding: 12px">
<section aria-label="Ticket" style="flex: 1; min-width: 0; background: {SURF}; border: 1px solid {LINE}; border-radius: 8px; display: flex; flex-direction: column; overflow: hidden">
<div style="display: flex; gap: 8px; padding: 10px 12px; border-bottom: 1px solid {LINE}">
<label style="flex: 1; height: 40px; border: 2px solid {NAVY}; border-radius: 6px; display: flex; align-items: center; gap: 8px; padding: 0 10px">{icon("barcode", 18, NAVY)}<input id="codigo" aria-label="Código" placeholder="Escaneá o escribí un código" style="border: 0; outline: 0; width: 100%; font-size: 15px; font-weight: 600"></label>
{btn("Buscar", "sec", "search", 40)}{btn("Consultar precio", "sec", "tag", 40)}
</div>
<div style="display: flex; align-items: center; gap: 10px; height: 26px; padding: 0 14px; background: {NAVY}; color: #fff; font-size: 11.5px; font-weight: 700">
<span style="width: 20px; flex: none"></span><span style="width: 68px; flex: none; text-align: right">Cantidad</span><span style="flex: 1">Producto</span><span style="width: 118px; flex: none; text-align: right">Precio</span><span style="width: 92px; flex: none; text-align: right">Importe</span></div>
<div role="table" aria-label="Productos del ticket" style="flex: 1; min-height: 0; overflow: hidden">{rows}</div>
<div style="display: flex; align-items: center; gap: 10px; margin: 0 12px 10px; padding: 8px 10px; border: 1px solid #C9D6EA; background: #F2F6FC; border-radius: 6px">
{icon("percent", 18, NAVY)}<span style="flex: 1; min-width: 0; font-size: 13px"><b>Llevando 100 g de queso cremoso: $300 menos.</b> <span style="color: {INK2}">Porque lleva jamón cocido.</span></span>
{btn("Agregar", "sec", None, 30)}{btn("No, gracias", "ghost", None, 30)}</div>
<div style="display: flex; gap: 8px; padding: 0 12px 10px">
{btn("Cliente", "sec", "user")}{btn("En espera · 2", "sec", "pause")}{btn("Descuento o recargo", "sec", "percent")}{btn("Más", "sec", "dots")}
</div>
<div style="flex: none; background: {YEL}; color: {NAVY2}; display: flex; align-items: center; gap: 16px; padding: 12px 14px">
<div style="flex: 1; min-width: 0"><div style="font-size: 12.5px; font-weight: 700">Total · {ARTICULOS}</div>
<div style="font-size: 44px; font-weight: 900; letter-spacing: -0.03em; line-height: 1.05">{TOTAL}</div></div>
<button type="button" style="height: 64px; padding: 0 28px; border-radius: 8px; border: 0; background: {NAVY}; color: #fff; font-size: 22px; font-weight: 800">Cobrar</button>
</div>
</section>
<aside aria-label="Productos rápidos" style="flex: none; width: {pw}px; background: {SURF}; border: 1px solid {LINE}; border-radius: 8px; display: flex; flex-direction: column; overflow: hidden">
<div role="tablist" style="display: flex; flex-wrap: wrap; gap: 2px; padding: 8px 8px 6px; border-bottom: 1px solid {LINE}">{tabs}</div>
<div style="flex: 1; min-height: 0; display: grid; grid-template-columns: repeat({cols}, minmax(0, 1fr)); gap: 6px; padding: 8px; align-content: start">{quick}</div>
<a href="#" style="display: flex; align-items: center; gap: 8px; padding: 10px 12px; border-top: 1px solid {LINE}; color: {INK}; text-decoration: none; font-weight: 600; font-size: 13px">{icon("transfer", 16, NAVY)}Cobros recibidos<span style="margin-left: auto; white-space: nowrap; background: {NAVY}; color: #fff; border-radius: 10px; padding: 1px 8px; font-size: 12px; font-weight: 700">2 nuevos</span></a>
</aside>
</div></div>"""
    return page(f"{NAME} · Caja · {w}", w, body, BG, INK)


def cobro(w):
    wide = w >= 1300
    dw = min(w - 56, 1120)
    def parte(n, name, ic, monto, estado):
        on = estado == "on"
        st = f"background: {NAVY}; color: #fff; border: 1px solid {NAVY}" if on else f"background: #fff; border: 1px solid {LINE}"
        mark = ('<span style="font-weight: 700; font-size: 12px">A la vista</span>' if on else
                f'<span style="display: flex; align-items: center; gap: 3px; color: {GREEN}; font-weight: 700; font-size: 12px">{icon("check", 14)}Listo</span>')
        return (f'<button type="button" aria-pressed="{"true" if on else "false"}" style="height: 58px; border-radius: 6px; padding: 0 12px; display: flex; align-items: center; gap: 10px; text-align: left; {st}">'
                f'{icon(ic, 20)}<span style="flex: 1; min-width: 0"><span style="display: block; font-size: 12.5px; opacity: .85">Parte {n} · {name}</span>'
                f'<span style="display: block; font-weight: 800; font-size: 16px">{monto}</span></span>{mark}</button>')
    def seg(sel):
        out = ""
        for n, ic in (("Efectivo", "cash"), ("Transferencia", "transfer"), ("QR", "qr"), ("Tarjeta", "card"), ("Fiado", "book")):
            on = n == sel
            st = f"background: {NAVY}; color: #fff; border-color: {NAVY}" if on else f"background: #fff; color: {INK}; border-color: #8793A3"
            i = icon(ic, 15) if wide else ""
            out += f'<button type="button" aria-pressed="{"true" if on else "false"}" style="flex: 1 1 auto; height: 36px; padding: 0 8px; border: 1px solid; margin-left: -1px; font-weight: 600; font-size: {13.5 if wide else 12.5}px; display: flex; align-items: center; justify-content: center; gap: 6px; white-space: nowrap; {st}">{i}{n}</button>'
        return f'<div role="group" aria-label="Medio de pago de esta parte" style="display: flex; padding-left: 1px">{out}</div>'
    def cuenta(nombre, det, on):
        bd = f"2px solid {NAVY}" if on else f"1px solid #8793A3"
        dot = (f'<span style="width: 16px; height: 16px; border-radius: 50%; border: 5px solid {NAVY}; flex: none"></span>' if on
               else '<span style="width: 16px; height: 16px; border-radius: 50%; border: 1.5px solid #7D8896; flex: none"></span>')
        if wide:
            return (f'<label style="border: {bd}; border-radius: 6px; height: 44px; padding: 0 12px; display: flex; gap: 10px; align-items: center; background: #fff">{dot}'
                    f'<b style="white-space: nowrap">{nombre}</b><span style="font-size: 12.5px; color: {INK2}; white-space: nowrap">{det}</span></label>')
        return (f'<label style="border: {bd}; border-radius: 6px; height: 50px; padding: 0 12px; display: flex; gap: 10px; align-items: center; background: #fff">{dot}'
                f'<span><b style="display: block; line-height: 1.25">{nombre}</b><span style="display: block; font-size: 12.5px; color: {INK2}; white-space: nowrap">{det}</span></span></label>')
    body = f"""<div style="flex: 1; display: flex; align-items: center; justify-content: center; background: #7E8CA3">
<div role="dialog" aria-label="Cobrar" style="width: {dw}px; height: 700px; background: {BG}; border-radius: 10px; overflow: hidden; display: flex; flex-direction: column; border: 1px solid {NAVY2}">
<div style="flex: none; height: 50px; background: {NAVY}; color: #fff; display: flex; align-items: center; padding: 0 8px 0 18px; gap: 12px">
<h1 style="margin: 0; font-size: 18px; font-weight: 800">Cobrar el ticket</h1><span style="flex: 1"></span>
<span style="display: flex; align-items: center; gap: 6px; font-size: 12.5px; color: #D7E0EE">{icon("barcode", 15)}El lector espera hasta terminar el cobro</span>
<button type="button" aria-label="Cerrar" style="width: 36px; height: 36px; border: 0; border-radius: 6px; background: transparent; color: #fff; display: flex; align-items: center; justify-content: center">{icon("x", 18)}</button></div>
<div style="flex: 1; min-height: 0; display: flex; gap: 12px; padding: 12px">
<div style="flex: none; width: 236px; display: flex; flex-direction: column; gap: 6px">
<h2 style="margin: 0; font-size: 12px; font-weight: 700; color: {INK2}; padding: 0 2px 2px">Partes del pago</h2>
{parte(1, "Efectivo", "cash", EFECTIVO, "ok")}
{parte(2, "Transferencia", "transfer", TRANSF, "on")}
<button type="button" style="height: 44px; border-radius: 6px; border: 1.5px dashed {NAVY}; background: transparent; color: {NAVY}; font-weight: 700; font-size: 13.5px; display: flex; align-items: center; justify-content: center; gap: 6px">{icon("plus", 16)}Agregar otro pago</button>
<div style="display: flex; align-items: center; gap: 6px; padding: 6px 2px 0; color: {GREEN}; font-weight: 700; font-size: 13px">{icon("check", 16)}Completo: no falta nada</div>
<div style="font-size: 12.5px; color: {INK2}; padding: 0 2px">Si agregás otro pago, se descuenta de la parte que estás viendo.</div>
</div>
<div style="flex: 1; min-width: 0; background: {SURF}; border: 1px solid {LINE}; border-radius: 8px; padding: 14px 16px; display: flex; flex-direction: column; gap: 12px">
<div style="display: flex; align-items: center; gap: 10px"><h2 style="margin: 0; font-size: 17px; font-weight: 800; white-space: nowrap">Parte 2</h2><span style="flex: 1"></span>{btn("Quitar esta parte", "danger", "x", 32)}</div>
{seg("Transferencia")}
<div style="display: flex; gap: 12px; align-items: flex-end">{field("Monto de esta parte", "20.632,50", w=190, suffix="$", fid="monto")}
<span style="font-size: 13px; color: {INK2}; padding-bottom: 8px">Es lo que falta después del efectivo.</span></div>
<div><div style="font-size: 12px; font-weight: 600; color: {INK2}; margin-bottom: 4px">Cuenta que recibe</div>
<div style="display: flex; flex-direction: column; gap: 6px">{cuenta("Mercado Pago · Local", "elmolino.mp · CUIT 27-18456789-3", True)}{cuenta("Mercado Pago · Verdulería", "verdu.molino · CUIT 20-30111222-7", False)}</div></div>
<div style="border: 1px solid #C9D6EA; background: #F2F6FC; border-radius: 6px; padding: 10px 12px; display: flex; gap: 10px; align-items: flex-start">{icon("info", 20, NAVY)}
<div style="font-size: 13.5px"><b>Que transfiera {TRANSF}, el monto exacto, al alias elmolino.mp.</b><br><span style="color: {INK2}">Buscamos el pago en la cuenta. Si lo ves en el celular y no aparece, lo podés</span> <a href="#" style="color: {NAVY}; font-weight: 600">confirmar a mano</a>.</div></div>
<div style="display: flex; gap: 8px; align-items: flex-start; font-size: 13px">{icon("check", 17, GREEN)}<span><b>Esta parte se factura sola:</b> Factura C por {TRANSF}. El efectivo no se factura. Va por el 62&nbsp;% del tope anual.</span></div>
<span style="flex: 1"></span>
<div style="display: flex; gap: 8px; align-items: center">{btn("Identificar cliente", "sec", "user")}<span style="font-size: 12.5px; color: {INK2}">Opcional: DNI, CUIT o CUIL para la factura.</span></div>
</div>
<div style="flex: none; width: {300 if wide else 268}px; display: flex; flex-direction: column; gap: 10px">
<div style="background: {YEL}; color: {NAVY2}; border-radius: 8px; padding: 12px 14px"><div style="font-size: 12.5px; font-weight: 700">Total del ticket</div><div style="font-size: {38 if wide else 34}px; font-weight: 900; letter-spacing: -0.03em; line-height: 1.1">{TOTAL}</div></div>
<div style="background: {SURF}; border: 1px solid {LINE}; border-radius: 8px; padding: 4px 14px">
<div style="display: flex; align-items: center; gap: 8px; height: 38px; border-bottom: 1px solid #E6EAF0"><span style="flex: 1">Efectivo</span><b>{EFECTIVO}</b></div>
<div style="display: flex; align-items: center; gap: 8px; height: 38px; border-bottom: 1px solid #E6EAF0"><span style="flex: 1">Transferencia</span><b>{TRANSF}</b></div>
<div style="display: flex; align-items: center; gap: 8px; height: 38px; border-bottom: 1px solid #E6EAF0"><span style="flex: 1">Falta cobrar</span><b>$0</b></div>
<div style="display: flex; align-items: center; gap: 8px; height: 38px"><span style="flex: 1">Vuelto en efectivo</span><b>$0</b></div></div>
<label style="display: flex; align-items: center; gap: 8px; font-size: 13.5px; padding: 0 2px"><input id="imprimir" type="checkbox" style="width: 16px; height: 16px; accent-color: {NAVY}">Imprimir el ticket</label>
<span style="flex: 1"></span>
<button type="button" style="height: 60px; border-radius: 8px; border: 0; background: {NAVY}; color: #fff; font-size: {19 if wide else 17}px; font-weight: 800">Esperar transferencia</button>
{btn("Volver al ticket", "sec", None, 38, "justify-content: center")}
</div></div></div></div>"""
    return page(f"{NAME} · Cobro mixto · {w}", w, body, BG, INK)


def ficha(w):
    wide = w >= 1300
    lw = 380 if wide else 236
    lst = ""
    for n, d, p, c, sel in PRODUCTOS[: 11]:
        st = f"background: #E3ECF8; border: 1px solid {NAVY}" if sel else "border: 1px solid transparent; border-bottom-color: #E6EAF0"
        det = d if wide else d.split(" · ")[0]
        lst += (f'<a href="#" style="display: flex; align-items: center; gap: 8px; height: 46px; padding: 0 10px; text-decoration: none; color: {INK}; border-radius: 5px; {st}">'
                f'<span style="flex: 1; min-width: 0"><span style="display: block; font-weight: 600; font-size: 13.5px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis">{n}</span>'
                f'<span style="display: block; font-size: 11.5px; color: {INK2}; white-space: nowrap; overflow: hidden; text-overflow: ellipsis">{det} · {c}</span></span>'
                f'<b style="font-size: 13.5px">{p}</b></a>')
    def sec(t):
        return f'<h2 style="margin: 0; height: 26px; padding: 0 10px; background: {NAVY}; color: #fff; font-size: 12px; font-weight: 700; display: flex; align-items: center; border-radius: 4px">{t}</h2>'
    hist = ""
    for i, (f, v) in enumerate(HISTORIAL):
        hh = [26, 34, 44][i]
        hist += (f'<div style="display: flex; flex-direction: column; align-items: center; gap: 2px; font-size: 11px; color: {INK2}"><b style="color: {INK}">{v}</b>'
                 f'<span style="width: 34px; height: {hh}px; background: {NAVY if i == 2 else "#A9BBD6"}; border-radius: 3px 3px 0 0"></span>{f}</div>')
    tabs = (f'<span style="height: 52px; display: flex; align-items: center; border-bottom: 3px solid {NAVY}; font-weight: 700; font-size: 13.5px">Productos · 1.248</span>'
            f'<span style="font-size: 13.5px; color: {INK2}; font-weight: 500">Grupos de precio · 14</span><span style="font-size: 13.5px; color: {INK2}; font-weight: 500">Categorías y rubros</span>'
            f'<span style="flex: 1"></span>{btn("Más", "sec", "down", 32)}{btn("Nuevo producto", "pri", "plus", 32)}')
    body = f"""{rail("Productos", w)}
<div style="flex: 1; min-width: 0; display: flex; flex-direction: column">
{header("Productos", tabs)}
<div style="flex: 1; min-height: 0; display: flex; gap: 12px; padding: 12px">
<section aria-label="Lista" style="flex: none; width: {lw}px; background: {SURF}; border: 1px solid {LINE}; border-radius: 8px; display: flex; flex-direction: column; overflow: hidden">
<div style="padding: 10px; border-bottom: 1px solid {LINE}; display: flex; flex-direction: column; gap: 8px">
<label style="height: 36px; border: 1px solid #8793A3; border-radius: 6px; display: flex; align-items: center; gap: 8px; padding: 0 10px">{icon("search", 16, INK2)}<input id="buscar" aria-label="Buscar" placeholder="Buscar por nombre o código" style="border: 0; outline: 0; width: 100%"></label>
<div style="display: flex; gap: {4 if wide else 2}px; font-size: {12.5 if wide else 11}px; font-weight: 600; letter-spacing: {0 if wide else -0.01}em"><span style="padding: 3px 7px; border-radius: 12px; background: {NAVY}; color: #fff">Todos</span><span style="padding: 3px 7px; border-radius: 12px; border: 1px solid #8793A3">Pesables</span><span style="padding: 3px 7px; border-radius: 12px; border: 1px solid #8793A3">Genéricos</span><span style="padding: 3px 7px; border-radius: 12px; border: 1px solid #8793A3; white-space: nowrap">{"De baja" if wide else "Baja"}</span></div></div>
<div style="flex: 1; min-height: 0; overflow: hidden; padding: 6px; display: flex; flex-direction: column; gap: 1px">{lst}</div></section>
<section aria-label="Ficha" style="flex: 1; min-width: 0; background: {SURF}; border: 1px solid {LINE}; border-radius: 8px; display: flex; flex-direction: column; overflow: hidden">
<div style="display: flex; align-items: center; gap: 12px; padding: 8px 14px; border-bottom: 1px solid {LINE}">
<div style="flex: none; width: 48px; height: 48px; border: 1px dashed #8793A3; border-radius: 6px; display: flex; align-items: center; justify-content: center; color: {INK2}">{icon("image", 24)}</div>
<div style="flex: 1; min-width: 0"><div style="font-size: {20 if wide else 17}px; font-weight: 800; letter-spacing: -0.01em; line-height: 1.15">Coca-Cola 2,25 L</div>
<div style="display: flex; align-items: center; gap: 6px; font-size: 12.5px; color: {INK2}">{chip("Almacén", 16)}<span style="white-space: nowrap; overflow: hidden; text-overflow: ellipsis">Almacén · Gaseosas · Coca-Cola · 2.250 ml</span></div></div>
{btn("Foto", "sec", "image", 34) if wide else ""}{btn("Etiqueta", "sec", "printer", 34)}{btn("Dar de baja" if wide else "Baja", "danger", None, 34)}{btn("Guardar", "pri", "check", 34)}</div>
<div style="flex: 1; min-height: 0; display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 14px; padding: 10px 14px">
<div style="display: flex; flex-direction: column; gap: {9 if wide else 6}px">{sec("Datos")}
<div style="display: flex">{field("Nombre", "Coca-Cola 2,25 L", fid="nombre")}</div>
<div style="display: flex; gap: 8px">{field("Marca", "Coca-Cola", fid="marca")}{field("Contenido neto", "2250", suffix="ml", fid="neto")}</div>
<div style="display: flex; gap: 8px">{field("Categoría", "Gaseosas", suffix="Almacén" if wide else "", fid="cat")}{field("Proveedor", "Distribuidora Sur", fid="prov")}</div>
<div style="display: flex; gap: 8px">{field("Se vende", "Por unidad", fid="tipo")}{field("Referencia", "1042", fid="ref")}</div>
{sec("Códigos de barras")}
<div style="display: flex; gap: 8px">{field("Código principal", "7790895000997", flex="2", fid="c1")}{field("Unidades", "1", fid="u1")}{field("Precio pack", "", fid="p1")}</div>
<div style="display: flex; gap: 8px">{field("Otro código o pack", "7790895001000", flex="2", fid="c2")}{field("Unidades", "6", fid="u2")}{field("Precio pack", "22.500", suffix="$", fid="p2")}</div>
<div style="display: flex">{btn("Agregar código o pack", "sec", "plus", 32)}</div>
</div>
<div style="display: flex; flex-direction: column; gap: {9 if wide else 6}px">{sec("Precio")}
<div style="background: {YEL}; color: {NAVY2}; border-radius: 6px; padding: 8px 12px; display: flex; align-items: center; gap: 10px"><div style="flex: 1"><div style="font-size: 12px; font-weight: 700">Precio de venta</div><div style="font-size: 32px; font-weight: 900; letter-spacing: -0.03em; line-height: 1.1">$3.950</div></div><span style="font-size: 12px; font-weight: 600; text-align: right">Cambió el 15/12<br>hace 7 días</span></div>
<div style="display: flex; gap: 8px; align-items: flex-start; padding: 8px 10px; border: 1px solid #C9D6EA; background: #F2F6FC; border-radius: 6px; font-size: 12.5px">{icon("group", 17, NAVY)}<span><b>Precio del grupo «Coca-Cola 2,25 L».</b> Cambiarlo cambia los 3 productos. <a href="#" style="color: {NAVY}; font-weight: 600">Ver grupo</a></span></div>
<div style="display: flex; gap: 8px">{field("Costo", "2.480", suffix="$", fid="costo")}{field("Impuestos", "+ IVA 21 %", fid="iva")}{field("Margen", "30", suffix="%", fid="margen")}</div>
<div style="font-size: 13px; padding: 2px 2px"><b>Costo final $3.000,80 · Ganás $949,20 (31,6 %)</b><br><span style="color: {INK2}; font-size: 12px">El precio calculado se redondea hacia arriba a $50.</span></div>
{sec("Historial del precio")}
<div style="display: flex; align-items: flex-end; gap: 16px; padding: 2px 6px">{hist}<span style="flex: 1; font-size: 12.5px; color: {INK2}; text-align: right; align-self: center">+16&nbsp;% desde el 12/10</span></div>
{sec("Stock y vencimiento")}
<div style="display: flex; gap: 8px; align-items: flex-end">{field("Stock", "18", suffix="u.", fid="stock")}{btn("Ajustar", "sec", None, 34)}{field("Nota de vencimiento", "Lote nuevo vence 02/2027", flex="2", fid="nota")}</div>
</div></div></section>
</div></div>"""
    return page(f"{NAME} · Ficha de producto · {w}", w, body, BG, INK)


SCREENS = [("Caja", caja), ("Cobro", cobro), ("Ficha", ficha)]


def variante(nombre, idea, mapa):
    import types
    def tr(fn):
        def g(w):
            h = fn(w)
            for a, b in mapa.items():
                h = h.replace(a, "\x00" + b[1:])
            return h.replace("\x00", "#").replace(NAME, nombre)
        return g
    return types.SimpleNamespace(NAME=nombre, IDEA=idea, SCREENS=[(n, tr(f)) for n, f in SCREENS])

_K = ["#13315C", "#0E2647", "#FFC627", "#FFF3C7", "#EEF1F5", "#D3DAE3", "#E3ECF8", "#F2F6FC", "#C9D6EA", "#8793A3", "#D7E0EE", "#2B4A78", "#A9BBD6", "#7E8CA3"]
VARIANTES = [
    ("A2", variante("A2 · Verde y zapallo", "verde botella con el total en naranja zapallo; lo más cerca de un almacén de barrio",
        dict(zip(_K, ["#1B4B3A", "#12352A", "#F6A23A", "#FFEBD0", "#F1F3EE", "#D5DAD0", "#E2EFE8", "#F1F7F3", "#C5DACE", "#AEB9AF", "#D8E6DE", "#2F6450", "#A9C7B8", "#7F9087"])))),
    ("A3", variante("A3 · Bordó y crema", "bordó de fiambrería con el total en crema; más cálido y más tranquilo",
        dict(zip(_K, ["#6B1D2A", "#4A121C", "#F2DFB4", "#FBF1DC", "#F5F1EC", "#DDD5CB", "#F6E6E8", "#FBF4F4", "#E3C6CA", "#BDB3A8", "#F0DADD", "#873342", "#D3A5AC", "#94817F"])))),
    ("A4", variante("A4 · Grafito y naranja", "gris oscuro neutro con el total en naranja; el más sobrio, el color queda solo para lo importante",
        dict(zip(_K, ["#22262E", "#14171C", "#FF8A1F", "#FFE8D2", "#F0F1F3", "#D6D9DE", "#E9EBEF", "#F5F6F8", "#CDD1D8", "#ADB2BB", "#D9DCE2", "#3C424E", "#B4B9C3", "#84888F"])))),
]
