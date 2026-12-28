"""Dirección B · «Pizarra»: barra verde arriba, el ticket siempre a la derecha como una
columna de papel, y los precios en lista con línea de puntos, como la pizarra del local."""
from common import *

NAME = "B · Pizarra"
IDEA = "como la pizarra de precios del local: barra verde arriba, el ticket fijo a la derecha sobre fondo crema y las listas con nombre, puntos y precio"
GR, GR2 = "#1F4D3A", "#163A2B"
BG, SURF, PAPER, LINE, LINE2 = "#F4F1EA", "#FFFFFF", "#FBF6E6", "#B9B3A3", "#E4DFD2"
INK, INK2 = "#1D1B16", "#5A5548"
RED, OK, AMB = "#A82A1E", "#1F6B3F", "#8A4B00"
btn, field = kit(GR, "#fff", SURF, INK, INK2, LINE, RED, 4)
DOTS = f'<span aria-hidden="true" style="flex: 1; min-width: 12px; border-bottom: 2px dotted #A8A294; transform: translateY(-4px)"></span>'


def top(active, w):
    wide = w >= 1300
    names = NAV[:10] if wide else NAV[:7]
    items = ""
    for n in names:
        on = n == active
        st = f"background: {PAPER}; color: {GR2}; font-weight: 700" if on else "color: #DCE8E0; font-weight: 500"
        items += f'<a href="#" style="height: 44px; display: flex; align-items: center; padding: 0 {12 if wide else 10}px; text-decoration: none; font-size: 13.5px; white-space: nowrap; {st}">{n}</a>'
    items += f'<a href="#" style="height: 44px; display: flex; align-items: center; gap: 4px; padding: 0 10px; text-decoration: none; font-size: 13.5px; color: #DCE8E0">Más{icon("down", 14)}</a>'
    return (f'<nav aria-label="Principal" style="flex: none; height: 44px; background: {GR}; display: flex; align-items: center; padding: 0 12px 0 14px">'
            f'<span style="color: #fff; font-weight: 800; font-size: 16px; margin-right: 12px; white-space: nowrap">El Molino</span>{items}<span style="flex: 1"></span>'
            f'<span style="color: #fff; font-size: 12.5px; white-space: nowrap"><b>Ana</b> · Cajero · 10:42</span></nav>')


def ticket_col(tw, pie):
    rows = ""
    for i, (c, d, det, imp, r) in enumerate(TICKET):
        last = i == len(TICKET) - 1
        st = f"background: #fff; outline: 2px solid {GR}; outline-offset: -2px" if last else f"border-bottom: 1px solid {LINE2}"
        rows += (f'<div role="row" style="height: 42px; padding: 0 12px; display: flex; flex-direction: column; justify-content: center; {st}">'
                 f'<div style="display: flex; align-items: baseline; gap: 6px"><span style="font-weight: {700 if last else 600}; white-space: nowrap; overflow: hidden; text-overflow: ellipsis">{d}</span>{DOTS}<b style="white-space: nowrap">{imp}</b></div>'
                 f'<div style="font-size: 12px; color: {INK2}; white-space: nowrap">{c} × {det} · {r}</div></div>')
    return (f'<aside aria-label="Ticket" style="flex: none; width: {tw}px; background: {PAPER}; border-left: 1px solid {LINE}; display: flex; flex-direction: column">'
            f'<div style="height: 40px; flex: none; display: flex; align-items: center; gap: 8px; padding: 0 12px; border-bottom: 2px solid {INK}"><h2 style="margin: 0; font-size: 14.5px; font-weight: 800">Ticket</h2><span style="font-size: 12.5px; color: {INK2}; white-space: nowrap">{ARTICULOS}</span><span style="flex: 1"></span><span style="font-size: 12.5px; color: {INK2}; white-space: nowrap">{"Consumidor final" if tw > 340 else ""}</span></div>'
            f'<div role="table" aria-label="Productos del ticket" style="flex: 1; min-height: 0; overflow: hidden">{rows}</div>{pie}</aside>')


def total_block(extra):
    return (f'<div style="flex: none; border-top: 2px solid {INK}; padding: 10px 12px 12px; display: flex; flex-direction: column; gap: 8px">'
            f'<div style="display: flex; align-items: baseline; gap: 8px"><span style="font-weight: 700; font-size: 14px">Total</span>{DOTS}<span style="font-size: 38px; font-weight: 800; letter-spacing: -0.03em; line-height: 1">{TOTAL}</span></div>{extra}</div>')


def caja(w):
    wide = w >= 1300
    tw = 420 if wide else 360
    tabs = ""
    for i, t in enumerate(TABS):
        st = f"border-bottom: 3px solid {GR}; color: {INK}; font-weight: 700" if i == 0 else f"border-bottom: 3px solid transparent; color: {INK2}; font-weight: 500"
        tabs += f'<button type="button" role="tab" style="height: 36px; padding: 0 2px; margin-right: 14px; border: 0; background: transparent; font-size: 13px; white-space: nowrap; {st}">{t}</button>'
    quick = ""
    for n, p, r, cod in RAPIDOS[:16]:
        quick += (f'<button type="button" style="height: 36px; border: 0; border-bottom: 1px solid {LINE2}; background: transparent; display: flex; align-items: baseline; gap: 6px; padding: 9px 4px 0; text-align: left">'
                  f'<span style="font-weight: 600; font-size: 13.5px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis">{n}</span><span style="font-size: 11.5px; color: {INK2}; white-space: nowrap">{cod}</span>{DOTS}<b style="font-size: 13.5px; white-space: nowrap">{p}</b></button>')
    pie = total_block(f'<button type="button" style="height: 56px; border: 0; border-radius: 4px; background: {GR}; color: #fff; font-size: 20px; font-weight: 800">Cobrar</button>')
    body = f"""<div style="flex: 1; min-width: 0; display: flex; flex-direction: column">
{top("Caja", w)}
<div style="flex: 1; min-height: 0; display: flex">
<main style="flex: 1; min-width: 0; display: flex; flex-direction: column; padding: 14px 16px; gap: 10px">
<div style="display: flex; gap: 8px; align-items: center">
<label style="flex: 1; height: 42px; border: 2px solid {GR}; border-radius: 4px; background: #fff; display: flex; align-items: center; gap: 8px; padding: 0 10px">{icon("barcode", 18, GR)}<input id="codigo" aria-label="Código" placeholder="Escaneá o escribí un código" style="border: 0; outline: 0; width: 100%; font-size: 15px; font-weight: 600"></label>
{btn("Buscar", "sec", "search", 42)}{btn("Consultar precio", "sec", "tag", 42)}</div>
<div style="display: flex; gap: 6px; align-items: center; flex-wrap: nowrap">
{btn("Cliente", "sec", "user")}{btn("En espera · 2", "sec", "pause")}{btn("Descuento", "sec", "percent")}{btn("Más", "sec", "dots")}
<span style="flex: 1"></span><span style="display: flex; align-items: center; gap: 5px; font-size: 12.5px; font-weight: 700; color: {GR}; white-space: nowrap">{icon("barcode", 15)}Modo Escaneo</span></div>
<section aria-label="Productos rápidos" style="flex: 1; min-height: 0; background: {SURF}; border: 1px solid {LINE}; border-radius: 4px; display: flex; flex-direction: column; overflow: hidden">
<div role="tablist" style="display: flex; padding: 0 14px; border-bottom: 1px solid {LINE2}">{tabs}</div>
<div style="flex: 1; min-height: 0; display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); column-gap: 24px; padding: 4px 14px; align-content: start">{quick}</div></section>
<div style="display: flex; align-items: center; gap: 10px; padding: 8px 10px; border: 1px solid {LINE}; background: {PAPER}; border-radius: 4px">
{icon("percent", 18, GR)}<span style="flex: 1; min-width: 0; font-size: 13px"><b>Llevando 100 g de queso cremoso: $300 menos.</b>{' <span style="color: ' + INK2 + '">Porque lleva jamón cocido.</span>' if wide else ''}</span>
{btn("Agregar", "sec", None, 30)}{btn("No, gracias", "ghost", None, 30)}</div>
<div style="display: flex; align-items: center; gap: 16px; font-size: 13px; font-weight: 600; white-space: nowrap">
<a href="#" style="display: flex; gap: 5px; align-items: center; color: {AMB}">{icon("alert", 15)}1 sin facturar</a>
<a href="#" style="display: flex; gap: 5px; align-items: center; color: {GR}">{icon("transfer", 15)}2 cobros recibidos nuevos</a>
<span style="flex: 1"></span><a href="#" style="color: {INK}">Notas · 1</a><a href="#" style="color: {INK}">Teclas</a><a href="#" style="color: {INK}">Caja y turno</a></div>
</main>
{ticket_col(tw, pie)}
</div></div>"""
    return page(f"{NAME} · Caja · {w}", w, body, BG, INK)


def cobro(w):
    wide = w >= 1300
    tw = 420 if wide else 320
    pie = total_block(f'<div style="display: flex; justify-content: space-between; font-size: 13px"><span>Efectivo</span><b>{EFECTIVO}</b></div><div style="display: flex; justify-content: space-between; font-size: 13px"><span>Transferencia</span><b>{TRANSF}</b></div><div style="display: flex; align-items: center; gap: 6px; color: {OK}; font-weight: 700; font-size: 13.5px">{icon("check", 16)}Completo: no falta nada</div>')
    def medios(sel):
        out = ""
        for n, ic in (("Efectivo", "cash"), ("Transferencia", "transfer"), ("QR", "qr"), ("Tarjeta", "card"), ("Fiado", "book")):
            on = n == sel
            st = f"background: {GR}; color: #fff; border-color: {GR}" if on else f"background: #fff; color: {INK}; border-color: {LINE}"
            out += f'<button type="button" aria-pressed="{"true" if on else "false"}" style="height: 34px; padding: 0 {10 if wide else 7}px; border: 1px solid; margin-left: -1px; font-weight: 600; font-size: 13px; display: flex; align-items: center; gap: 5px; white-space: nowrap; {st}">{icon(ic, 15)}{n}</button>'
        return f'<div role="group" aria-label="Medio de pago" style="display: flex; padding-left: 1px">{out}</div>'
    def cuenta(n, d, on):
        dot = (f'<span style="width: 16px; height: 16px; border-radius: 50%; border: 5px solid {GR}; flex: none"></span>' if on else f'<span style="width: 16px; height: 16px; border-radius: 50%; border: 1.5px solid {INK2}; flex: none"></span>')
        return f'<label style="display: flex; align-items: center; gap: 10px; height: 36px; padding: 0 10px; border-bottom: 1px solid {LINE2}; {"background: " + PAPER if on else ""}">{dot}<b style="white-space: nowrap">{n}</b><span style="font-size: 12.5px; color: {INK2}; white-space: nowrap; overflow: hidden; text-overflow: ellipsis">{d}</span></label>'
    body = f"""<div style="flex: 1; min-width: 0; display: flex; flex-direction: column">
<div style="flex: none; height: 44px; background: {GR}; color: #fff; display: flex; align-items: center; gap: 12px; padding: 0 14px">
{btn("Volver al ticket", "sec", None, 30)}<h1 style="margin: 0; font-size: 16px; font-weight: 800; white-space: nowrap">Cobrar · pago en 2 partes</h1><span style="flex: 1"></span><span style="display: flex; align-items: center; gap: 6px; font-size: 12.5px; white-space: nowrap">{icon("barcode", 15)}El lector espera hasta terminar el cobro</span></div>
<div style="flex: 1; min-height: 0; display: flex">
<main style="flex: 1; min-width: 0; overflow: hidden; display: flex; flex-direction: column; padding: 14px 16px; gap: 12px">
<section aria-label="Parte 1" style="background: {SURF}; border: 1px solid {LINE}; border-radius: 4px; padding: 10px 14px; display: flex; align-items: center; gap: 12px">
<span style="font-weight: 800; white-space: nowrap">1 · Efectivo</span>{DOTS}<b style="font-size: 17px">{EFECTIVO}</b>
<span style="display: flex; align-items: center; gap: 4px; color: {OK}; font-weight: 700; font-size: 12.5px; white-space: nowrap">{icon("check", 15)}Recibió {EFECTIVO}, sin vuelto</span>{btn("Cambiar", "sec", None, 30)}</section>
<section aria-label="Parte 2" style="flex: 1; min-height: 0; background: {SURF}; border: 2px solid {GR}; border-radius: 4px; padding: 12px 14px; display: flex; flex-direction: column; gap: 12px">
<div style="display: flex; align-items: center; gap: 12px"><span style="font-weight: 800; white-space: nowrap">2 · Transferencia</span>{DOTS}<b style="font-size: 17px">{TRANSF}</b>{btn("Quitar", "danger", "x", 30)}</div>
{medios("Transferencia")}
<div style="display: flex; gap: 12px; align-items: flex-end">{field("Monto de esta parte", "20.632,50", w=190, suffix="$", fid="monto", h=36)}<span style="font-size: 12.5px; color: {INK2}; padding-bottom: 9px">Es lo que falta después del efectivo.</span></div>
<div><div style="font-size: 11.5px; font-weight: 600; color: {INK2}; margin-bottom: 3px">Cuenta que recibe</div>
<div style="border: 1px solid {LINE}; border-radius: 4px; overflow: hidden">{cuenta("Mercado Pago · Local", "alias elmolino.mp · CUIT 27-18456789-3", True)}{cuenta("Mercado Pago · Verdulería", "alias verdu.molino · CUIT 20-30111222-7", False)}</div></div>
<div style="font-size: 13.5px; padding: 10px 12px; background: {PAPER}; border: 1px solid {LINE}; border-radius: 4px"><b>Que transfiera {TRANSF}, el monto exacto, al alias elmolino.mp.</b><br><span style="color: {INK2}">Buscamos el pago en la cuenta. Si lo ves en el celular y no aparece, lo podés</span> <a href="#" style="color: {GR}; font-weight: 600">confirmar a mano</a>.</div>
<div style="display: flex; gap: 8px; align-items: flex-start; font-size: 13px">{icon("check", 16, OK)}<span><b>Esta parte se factura sola:</b> Factura C por {TRANSF}. El efectivo no se factura. Va por el 62&nbsp;% del tope anual.</span></div>
<span style="flex: 1"></span>
</section>
<div style="display: flex; align-items: center; gap: 8px">{btn("Agregar otro pago" if wide else "Otro pago", "sec", "plus", 38)}{btn("Identificar cliente" if wide else "Cliente", "sec", "user", 38)}
<label style="display: flex; align-items: center; gap: 6px; font-size: 13px; margin-left: 6px; white-space: nowrap"><input id="imprimir" type="checkbox" style="width: 16px; height: 16px; accent-color: {GR}">Imprimir el ticket</label><span style="flex: 1"></span>
<button type="button" style="height: 54px; padding: 0 26px; border: 0; border-radius: 4px; background: {GR}; color: #fff; font-size: 18px; font-weight: 800; white-space: nowrap">Esperar transferencia</button></div>
</main>
{ticket_col(tw, pie)}
</div></div>"""
    return page(f"{NAME} · Cobro mixto · {w}", w, body, BG, INK)


def ficha(w):
    wide = w >= 1300
    fw = 500 if wide else 440
    head = ""
    cols = (("Producto", "flex: 1; min-width: 0"), ("Rubro", "width: 96px; flex: none")) + ((("Cambió", "width: 128px; flex: none"),) if wide else ()) + (("Precio", "width: 96px; flex: none; text-align: right"),)
    for i, (c, st) in enumerate(cols):
        srt = icon("down", 12) if i == 0 else ""
        head += f'<span role="columnheader" style="{st}; display: flex; align-items: center; gap: 3px; {"justify-content: flex-end" if c == "Precio" else ""}">{c}{srt}</span>'
    rows = ""
    for n, d, p, c, sel in PRODUCTOS + [("Fideos Matarazzo tirabuzón 500 g", "Almacén · Matarazzo", "$1.650", "cambió hace 3 días", False), ("Azúcar Ledesma 1 kg", "Almacén · Ledesma", "$1.480", "cambió hace 2 semanas", False), ("Queso cremoso La Paulina", "Fiambrería · La Paulina · pesable", "$9.800/kg", "cambió hace 5 días", False), ("Banana", "Verdulería · pesable", "$2.200/kg", "cambió hoy", False)]:
        st = f"background: {PAPER}; outline: 2px solid {GR}; outline-offset: -2px; font-weight: 700" if sel else f"border-bottom: 1px solid {LINE2}"
        grp = f'<span title="En un grupo de precio" style="color: {GR}; display: flex">{icon("group", 14)}</span>' if "grupo" in d else ""
        rows += (f'<div role="row" style="height: 34px; display: flex; align-items: center; gap: 10px; padding: 0 12px; font-size: 13.5px; {st}">'
                 f'<span style="flex: 1; min-width: 0; display: flex; align-items: center; gap: 6px"><span style="white-space: nowrap; overflow: hidden; text-overflow: ellipsis">{n}</span>{grp}</span>'
                 f'<span style="width: 96px; flex: none; color: {INK2}; font-size: 12.5px">{d.split(" · ")[0]}</span>'
                 + (f'<span style="width: 128px; flex: none; color: {INK2}; font-size: 12.5px; white-space: nowrap">{c.replace("cambió ", "")}</span>' if wide else "")
                 + f'<b style="width: 96px; flex: none; text-align: right; white-space: nowrap">{p}</b></div>')
    def sec(t):
        return f'<h3 style="margin: 4px 0 0; font-size: 12.5px; font-weight: 800; border-bottom: 2px solid {INK}; padding-bottom: 3px">{t}</h3>'
    body = f"""<div style="flex: 1; min-width: 0; display: flex; flex-direction: column">
{top("Productos", w)}
<div style="flex: 1; min-height: 0; display: flex">
<main style="flex: 1; min-width: 0; display: flex; flex-direction: column; padding: 12px 14px; gap: 10px">
<div style="display: flex; align-items: center; gap: 8px"><h1 style="margin: 0; font-size: 19px; font-weight: 800">Productos</h1><span style="font-size: 12.5px; color: {INK2}; white-space: nowrap">1.248 en total</span><span style="flex: 1"></span>{btn("Grupos de precio", "sec", "group")}{btn("Nuevo", "pri", "plus")}</div>
<div style="display: flex; gap: 8px"><label style="flex: 1; height: 34px; border: 1px solid {LINE}; border-radius: 4px; background: #fff; display: flex; align-items: center; gap: 8px; padding: 0 10px">{icon("search", 16, INK2)}<input id="buscar" aria-label="Buscar producto" placeholder="Buscar por nombre, marca o código" style="border: 0; outline: 0; width: 100%"></label>{btn("Todos los rubros", "sec", "down")}{btn("Filtros", "sec", "down") if wide else ""}</div>
<div role="table" aria-label="Productos" style="flex: 1; min-height: 0; background: {SURF}; border: 1px solid {LINE}; border-radius: 4px; overflow: hidden">
<div role="row" style="height: 30px; display: flex; align-items: center; gap: 10px; padding: 0 12px; border-bottom: 2px solid {INK}; font-size: 12px; font-weight: 700">{head}</div>{rows}</div>
</main>
<aside aria-label="Ficha del producto" style="flex: none; width: {fw}px; background: {PAPER}; border-left: 1px solid {LINE}; display: flex; flex-direction: column; padding: 10px 14px; gap: 7px">
<div style="display: flex; align-items: center; gap: 10px"><div style="flex: none; width: 44px; height: 44px; border: 1px dashed {LINE}; border-radius: 4px; background: #fff; display: flex; align-items: center; justify-content: center; color: {INK2}">{icon("image", 22)}</div>
<div style="flex: 1; min-width: 0"><h2 style="margin: 0; font-size: 18px; font-weight: 800; white-space: nowrap; overflow: hidden; text-overflow: ellipsis">Coca-Cola 2,25 L</h2><div style="font-size: 12px; color: {INK2}; white-space: nowrap">Almacén · Gaseosas · 2.250 ml</div></div>
{btn("Etiqueta", "sec", "printer", 32)}{btn("Guardar", "pri", "check", 32)}</div>
<div style="display: flex; align-items: baseline; gap: 8px; border-top: 2px solid {INK}; border-bottom: 2px solid {INK}; padding: 6px 0"><span style="font-weight: 700">Precio de venta</span>{DOTS}<span style="font-size: 30px; font-weight: 800; letter-spacing: -0.03em; line-height: 1">$3.950</span></div>
<div style="display: flex; gap: 8px; font-size: 12.5px; align-items: flex-start">{icon("group", 16, GR)}<span><b>Es el precio del grupo «Coca-Cola 2,25 L».</b> Cambiarlo cambia los 3 productos. <a href="#" style="color: {GR}; font-weight: 600">Ver grupo</a></span></div>
<div style="display: flex; gap: 8px">{field("Costo", "2.480", suffix="$", fid="costo")}{field("Impuestos", "+ IVA 21 %", fid="iva")}{field("Margen", "30", suffix="%", fid="margen")}</div>
<div style="font-size: 12.5px"><b>Costo final $3.000,80 · Ganás $949,20 (31,6&nbsp;%)</b> · <span style="color: {INK2}">antes $3.650 (08/11) y $3.400 (12/10)</span></div>
{sec("Datos")}
<div style="display: flex; gap: 8px">{field("Nombre", "Coca-Cola 2,25 L", flex="2", fid="nombre")}{field("Marca", "Coca-Cola", fid="marca")}</div>
<div style="display: flex; gap: 8px">{field("Categoría", "Gaseosas", fid="cat")}{field("Proveedor", "Distribuidora Sur", fid="prov")}{field("Contenido", "2250", suffix="ml", fid="neto")}</div>
<div style="display: flex; gap: 8px">{field("Se vende", "Por unidad", fid="tipo")}{field("Referencia", "1042", fid="ref")}{field("Stock", "18", suffix="u.", fid="stock")}</div>
{sec("Códigos de barras y packs")}
<div style="display: flex; gap: 8px">{field("Código", "7790895000997", flex="2", fid="c1")}{field("Unidades", "1", fid="u1")}{field("Precio pack", "", fid="p1")}</div>
<div style="display: flex; gap: 8px">{field("", "7790895001000", flex="2", fid="c2")}{field("", "6", fid="u2")}{field("", "22.500", suffix="$", fid="p2")}</div>
<div style="display: flex; gap: 8px">{field("", "", flex="2", fid="c3")}{field("", "", fid="u3")}{field("", "", fid="p3")}</div>
{sec("Vencimiento")}
<div style="display: flex; gap: 8px; align-items: flex-end">{field("Nota", "Lote nuevo vence 02/2027", flex="2", fid="nota")}{btn("Dar de baja", "danger", None, 32)}</div>
</aside>
</div></div>"""
    return page(f"{NAME} · Ficha de producto · {w}", w, body, BG, INK)


SCREENS = [("Caja", caja), ("Cobro", cobro), ("Ficha", ficha)]
