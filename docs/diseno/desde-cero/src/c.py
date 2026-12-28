"""Dirección C · «Renglón»: todo el ancho para el ticket como una planilla densa, un solo
campo que escanea, busca y navega, y una franja negra abajo con el total y cobrar."""
from common import *

NAME = "C · Renglón"
IDEA = "como el cuaderno de fiados y los precios pintados en la vidriera: el ticket ocupa todo como una planilla, un solo campo escanea, busca y lleva a cualquier pantalla, y el total va en una franja negra con naranja"
BK, BK2 = "#16181D", "#2A2E37"
OR, OR_INK = "#FF8A1F", "#1A1000"
BG, SURF, LINE, LINE2 = "#FFFFFF", "#FFFFFF", "#9AA0AB", "#E3E5EA"
ZEBRA, SEL = "#F5F6F8", "#FFF0E0"
INK, INK2 = "#16181D", "#515866"
RED, OK, AMB = "#B3261E", "#1B6E3C", "#8A4B00"
btn, field = kit(BK, "#fff", SURF, INK, INK2, LINE, RED, 3)


def obtn(text, h=34, extra=""):
    return f'<button type="button" style="height: {h}px; padding: 0 16px; border: 0; border-radius: 3px; background: {OR}; color: {OR_INK}; font-weight: 800; white-space: nowrap; {extra}">{text}</button>'


def dbtn(text, ic=None):
    i = icon(ic, 15) if ic else ""
    return f'<button type="button" style="height: 32px; padding: 0 10px; border: 1px solid #5A6070; border-radius: 3px; background: transparent; color: #fff; font-weight: 600; font-size: 13px; display: flex; align-items: center; gap: 6px; white-space: nowrap">{i}{text}</button>'


def strip(seccion, w, extra="", mini=False):
    avisos = "" if mini else (f'<a href="#" style="display: flex; align-items: center; gap: 5px; color: #FFC078; font-weight: 700; font-size: 12.5px; white-space: nowrap">{icon("alert", 14)}1 sin facturar</a>'
            f'<a href="#" style="color: #fff; font-size: 12.5px; white-space: nowrap">2 cobros nuevos</a>')
    return (f'<nav aria-label="Principal" style="flex: none; height: 38px; background: {BK}; color: #fff; display: flex; align-items: center; gap: 10px; padding: 0 10px">'
            f'<button type="button" style="height: 28px; padding: 0 10px; border: 0; border-radius: 3px; background: {BK2}; color: #fff; font-weight: 700; font-size: 13px; display: flex; align-items: center; gap: 6px; white-space: nowrap">El Molino · {seccion}{icon("down", 14)}</button>'
            f'{extra}<span style="flex: 1"></span>'
            f'{avisos}<span style="font-size: 12.5px; white-space: nowrap; color: #D5D8DE"><b style="color: #fff">Ana</b> · Cajero · 10:42</span></nav>')


def tabla_ticket(w, sel_last=True, compact=False):
    wide = w >= 1300
    cols = [("N.º", "width: 28px; flex: none; text-align: right"), ("Cantidad", "width: 76px; flex: none; text-align: right"), ("Producto", "flex: 1; min-width: 0")]
    if wide and not compact:
        cols.append(("Rubro", "width: 110px; flex: none"))
    pw = 124 if (wide or not compact) else 0
    cols += ([("Precio", "width: 124px; flex: none; text-align: right")] if pw else []) + [("Importe", "width: 104px; flex: none; text-align: right")]
    if not compact:
        cols.append(("", "width: 92px; flex: none"))
    head = "".join(f'<span role="columnheader" style="{st}">{c}</span>' for c, st in cols)
    rows = ""
    for i, (c, d, det, imp, r) in enumerate(TICKET):
        last = sel_last and i == len(TICKET) - 1
        bg = f"background: {SEL}; outline: 2px solid {BK}; outline-offset: -2px; font-weight: 700" if last else (f"background: {ZEBRA}" if i % 2 else "")
        acts = ""
        if not compact:
            acts = (f'<span style="width: 92px; flex: none; display: flex; gap: 4px; justify-content: flex-end">' + "".join(
                f'<button type="button" aria-label="{lab}" style="width: 26px; height: 24px; border: 1px solid {LINE}; border-radius: 3px; background: #fff; display: flex; align-items: center; justify-content: center">{icon(ic, 13)}</button>'
                for lab, ic in (("Quitar uno", "minus"), ("Sumar uno", "plus"), ("Quitar del ticket", "x"))) + '</span>') if last else '<span style="width: 92px; flex: none"></span>'
        rub = f'<span style="width: 110px; flex: none; color: {INK2}; font-size: 12.5px; font-weight: 400">{r}</span>' if (wide and not compact) else ""
        rows += (f'<div role="row" style="height: 32px; display: flex; align-items: center; gap: 12px; padding: 0 12px; border-bottom: 1px solid {LINE2}; {bg}">'
                 f'<span style="width: 28px; flex: none; text-align: right; color: {INK2}; font-size: 12px; font-weight: 400">{i + 1}</span>'
                 f'<span style="width: 76px; flex: none; text-align: right; font-weight: 700">{c}</span>'
                 f'<span style="flex: 1; min-width: 0; white-space: nowrap; overflow: hidden; text-overflow: ellipsis">{d}</span>{rub}'
                 + (f'<span style="width: 124px; flex: none; text-align: right; color: {INK2}; font-size: 12.5px; font-weight: 400; white-space: nowrap">{det}</span>' if pw else "") +
                 f'<span style="width: 104px; flex: none; text-align: right; font-weight: 700">{imp}</span>{acts}</div>')
    return (f'<div role="table" aria-label="Productos del ticket" style="flex: 1; min-height: 0; overflow: hidden">'
            f'<div role="row" style="height: 26px; display: flex; align-items: center; gap: 12px; padding: 0 12px; border-bottom: 2px solid {BK}; font-size: 11.5px; font-weight: 700; color: {INK2}">{head}</div>{rows}</div>')


def caja(w, with_sheet=False):
    wide = w >= 1300
    qw = 250 if wide else 216
    quick = ""
    for i, (n, p, r, cod) in enumerate(RAPIDOS[:16]):
        quick += (f'<button type="button" style="height: 30px; border: 0; border-bottom: 1px solid {LINE2}; background: {ZEBRA if i % 2 else "#fff"}; display: flex; align-items: center; gap: 6px; padding: 0 10px; text-align: left">'
                  f'<span style="flex: 1; min-width: 0; font-weight: 600; font-size: 13px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis">{n}</span><span style="font-size: 12.5px; color: {INK2}; white-space: nowrap">{p}</span></button>')
    tabs = ""
    for i, t in enumerate(["Más usados", "Fiambrería", "Panadería", "Verdulería"] if wide else ["Más usados", "Por rubro"]):
        st = f"background: {BK}; color: #fff" if i == 0 else f"color: {INK2}"
        tabs += f'<button type="button" role="tab" style="height: 26px; padding: 0 7px; border: 0; border-radius: 3px; background: transparent; font-size: 12px; font-weight: 600; white-space: nowrap; {st}">{t}</button>'
    if wide:
        tabs = ""
        for i, t in enumerate(["Más usados", "Por rubro", "Otros"]):
            st = f"background: {BK}; color: #fff" if i == 0 else f"color: {INK2}"
            tabs += f'<button type="button" role="tab" style="height: 26px; padding: 0 8px; border: 0; border-radius: 3px; background: transparent; font-size: 12px; font-weight: 600; white-space: nowrap; {st}">{t}</button>'
    modo = f'<span style="display: flex; align-items: center; gap: 5px; font-size: 12.5px; font-weight: 700; color: #FFC078; white-space: nowrap">{icon("barcode", 15)}Modo Escaneo</span>'
    body = f"""<div style="flex: 1; min-width: 0; display: flex; flex-direction: column">
{strip("Caja", w, modo)}
<div style="flex: none; display: flex; gap: 8px; padding: 10px 12px; border-bottom: 1px solid {LINE2}">
<label style="flex: 1; height: 44px; border: 2px solid {BK}; border-radius: 3px; display: flex; align-items: center; gap: 10px; padding: 0 12px">{icon("barcode", 20)}<input id="codigo" aria-label="Código, nombre o acción" placeholder="{'Escaneá, buscá por nombre o escribí a dónde querés ir' if wide else 'Escaneá, buscá o escribí a dónde ir'}" style="border: 0; outline: 0; width: 100%; font-size: 16px; font-weight: 600"></label>
{btn("Consultar precio", "sec", "tag", 44)}{btn("Cliente", "sec", "user", 44)}{btn("En espera · 2", "sec", "pause", 44)}{btn("Descuento", "sec", "percent", 44)}{btn("Más", "sec", "dots", 44)}</div>
<div style="flex: 1; min-height: 0; display: flex">
<main style="flex: 1; min-width: 0; display: flex; flex-direction: column">
{tabla_ticket(w)}
<div style="flex: none; display: flex; align-items: center; gap: 10px; margin: 0 12px 10px; padding: 7px 10px; border: 1px solid {LINE}; border-radius: 3px">
{icon("percent", 17)}<span style="flex: 1; min-width: 0; font-size: 13px"><b>Llevando 100 g de queso cremoso: $300 menos.</b> <span style="color: {INK2}">Porque lleva jamón cocido.</span></span>
{btn("Agregar", "sec", None, 28)}{btn("No, gracias", "ghost", None, 28)}</div>
</main>
<aside aria-label="Productos rápidos" style="flex: none; width: {qw}px; border-left: 1px solid {LINE2}; display: flex; flex-direction: column">
<div role="tablist" style="height: 26px; flex: none; display: flex; align-items: center; gap: 2px; padding: 0 6px; border-bottom: 2px solid {BK}">{tabs}</div>
<div style="flex: 1; min-height: 0; display: flex; flex-direction: column; overflow: hidden">{quick}</div></aside>
</div>
<div style="flex: none; height: 76px; background: {BK}; color: #fff; display: flex; align-items: center; gap: 10px; padding: 0 12px 0 16px">
<div style="flex: none"><div style="font-size: 12px; color: #D5D8DE; white-space: nowrap">Total · {ARTICULOS}</div><div style="font-size: 38px; font-weight: 800; letter-spacing: -0.03em; line-height: 1.05; color: {OR}">{TOTAL}</div></div>
<span style="flex: 1"></span>{dbtn("Notas · 1", "note")}{dbtn("Teclas", "keyboard") if wide else ""}{dbtn("Caja y turno", "down")}
{obtn("Cobrar", 54, "font-size: 21px; padding: 0 40px")}</div>
</div>"""
    return body


def caja_page(w):
    return page(f"{NAME} · Caja · {w}", w, caja(w), BG, INK)


def cobro(w):
    wide = w >= 1300
    sw = 560 if wide else 500
    def seg(sel):
        out = ""
        for n, ic in (("Efectivo", "cash"), ("Transferencia", "transfer"), ("QR", "qr"), ("Tarjeta", "card"), ("Fiado", "book")):
            on = n == sel
            st = f"background: {BK}; color: #fff; border-color: {BK}" if on else f"background: #fff; color: {INK}; border-color: {LINE}"
            out += f'<button type="button" aria-pressed="{"true" if on else "false"}" style="flex: 1; height: 32px; padding: 0 4px; border: 1px solid; margin-left: -1px; font-weight: 600; font-size: 12.5px; display: flex; align-items: center; justify-content: center; gap: 5px; white-space: nowrap; {st}">{icon(ic, 14)}{n}</button>'
        return f'<div role="group" aria-label="Medio de pago" style="display: flex; padding-left: 1px">{out}</div>'
    def cuenta(n, d, on):
        dot = (f'<span style="width: 15px; height: 15px; border-radius: 50%; border: 5px solid {BK}; flex: none"></span>' if on else f'<span style="width: 15px; height: 15px; border-radius: 50%; border: 1.5px solid {INK2}; flex: none"></span>')
        return f'<label style="display: flex; align-items: center; gap: 8px; height: 32px; padding: 0 10px; border-bottom: 1px solid {LINE2}; {"background: " + SEL if on else ""}">{dot}<b style="white-space: nowrap; font-size: 13.5px">{n}</b><span style="font-size: 12px; color: {INK2}; white-space: nowrap; overflow: hidden; text-overflow: ellipsis">{d}</span></label>'
    under = f"""<div style="flex: 1; min-width: 0; display: flex; flex-direction: column; background: #D9DBE0">
{strip("Caja", w, mini=not wide)}
<div style="flex: none; padding: 10px 12px; background: #fff; border-bottom: 1px solid {LINE2}; display: flex; align-items: center; gap: 8px"><h2 style="margin: 0; font-size: 15px; font-weight: 800">Ticket</h2><span style="font-size: 12.5px; color: {INK2}">{ARTICULOS} · Consumidor final</span></div>
<div style="flex: 1; min-height: 0; display: flex; flex-direction: column; background: #fff">{tabla_ticket(w, sel_last=False, compact=True)}</div>
<div style="flex: none; height: 76px; background: {BK}; color: #fff; display: flex; align-items: center; padding: 0 16px"><div><div style="font-size: 12px; color: #D5D8DE">Total del ticket</div><div style="font-size: 38px; font-weight: 800; letter-spacing: -0.03em; line-height: 1.05; color: {OR}">{TOTAL}</div></div></div>
</div>"""
    sheet = f"""<div role="dialog" aria-label="Cobrar" style="flex: none; width: {sw}px; background: #fff; border-left: 2px solid {BK}; display: flex; flex-direction: column">
<div style="flex: none; height: 38px; display: flex; align-items: center; gap: 10px; padding: 0 6px 0 14px; border-bottom: 2px solid {BK}"><h1 style="margin: 0; font-size: 16px; font-weight: 800">Cobrar</h1><span style="font-size: 12.5px; color: {INK2}">2 partes · el lector espera</span><span style="flex: 1"></span>
<button type="button" aria-label="Cerrar" style="width: 30px; height: 30px; border: 0; border-radius: 3px; background: transparent; display: flex; align-items: center; justify-content: center">{icon("x", 18)}</button></div>
<div style="flex: 1; min-height: 0; display: flex; flex-direction: column; padding: 10px 14px; gap: 9px">
<div role="table" aria-label="Partes del pago" style="border: 1px solid {LINE}; border-radius: 3px; overflow: hidden">
<div role="row" style="height: 34px; display: flex; align-items: center; gap: 8px; padding: 0 10px; border-bottom: 1px solid {LINE2}">{icon("check", 15, OK)}<b>1 · Efectivo</b><span style="font-size: 12.5px; color: {INK2}; white-space: nowrap">recibió {EFECTIVO}, sin vuelto</span><span style="flex: 1"></span><b>{EFECTIVO}</b></div>
<div role="row" style="height: 34px; display: flex; align-items: center; gap: 8px; padding: 0 10px; background: {SEL}; outline: 2px solid {BK}; outline-offset: -2px">{icon("transfer", 15)}<b>2 · Transferencia</b><span style="font-size: 12.5px; color: {INK2}">a la vista</span><span style="flex: 1"></span><b>{TRANSF}</b></div>
</div>
<div style="display: flex; align-items: center; gap: 8px"><span style="display: flex; align-items: center; gap: 5px; color: {OK}; font-weight: 700; font-size: 13px; white-space: nowrap">{icon("check", 15)}Completo: no falta nada</span><span style="flex: 1"></span>{btn("Agregar otro pago" if wide else "Otro pago", "sec", "plus", 30)}{btn("Quitar esta parte" if wide else "Quitar", "danger", "x", 30)}</div>
<h2 style="margin: 4px 0 0; font-size: 13px; font-weight: 800; border-bottom: 2px solid {BK}; padding-bottom: 3px">Parte 2</h2>
{seg("Transferencia")}
<div style="display: flex; gap: 10px; align-items: flex-end">{field("Monto de esta parte", "20.632,50", w=180, suffix="$", fid="monto", h=36)}<span style="font-size: 12.5px; color: {INK2}; padding-bottom: 9px">Es lo que falta después del efectivo.</span></div>
<div><div style="font-size: 11.5px; font-weight: 600; color: {INK2}; margin-bottom: 2px">Cuenta que recibe</div>
<div style="border: 1px solid {LINE}; border-radius: 3px; overflow: hidden">{cuenta("Mercado Pago · Local", "elmolino.mp · CUIT 27-18456789-3", True)}{cuenta("Mercado Pago · Verdulería", "verdu.molino · CUIT 20-30111222-7", False)}</div></div>
<div style="font-size: 13px; padding: 8px 10px; border: 1px solid {LINE}; border-radius: 3px"><b>Que transfiera {TRANSF}, el monto exacto, al alias elmolino.mp.</b> <span style="color: {INK2}">Buscamos el pago en la cuenta. Si lo ves en el celular y no aparece, lo podés</span> <a href="#" style="color: {INK}; font-weight: 700">confirmar a mano</a>.</div>
<div style="display: flex; gap: 8px; align-items: flex-start; font-size: 12.5px">{icon("check", 15, OK)}<span><b>Esta parte se factura sola:</b> Factura C por {TRANSF}. El efectivo no se factura. Va por el 62&nbsp;% del tope anual.</span></div>
<span style="flex: 1"></span>
<div style="display: flex; align-items: center; gap: 10px">{btn("Identificar cliente", "sec", "user", 32)}<label style="display: flex; align-items: center; gap: 6px; font-size: 13px; white-space: nowrap"><input id="imprimir" type="checkbox" style="width: 15px; height: 15px; accent-color: {BK}">Imprimir el ticket</label></div>
</div>
<div style="flex: none; height: 76px; background: {BK}; display: flex; align-items: center; gap: 10px; padding: 0 12px">{dbtn("Volver al ticket")}<span style="flex: 1"></span>{obtn("Esperar transferencia", 54, "font-size: 18px; padding: 0 24px")}</div>
</div>"""
    return page(f"{NAME} · Cobro mixto · {w}", w, under + sheet, BG, INK)


def ficha(w):
    wide = w >= 1300
    def sec(t):
        return f'<h2 style="margin: 0; font-size: 13px; font-weight: 800; border-bottom: 2px solid {BK}; padding-bottom: 3px">{t}</h2>'
    crumbs = (f'<a href="#" style="color: #D5D8DE; font-size: 13px; white-space: nowrap">Productos</a>{icon("chevron", 13, "#D5D8DE")}<span style="font-size: 13px; font-weight: 700; white-space: nowrap">Coca-Cola 2,25 L</span>')
    hist = "".join(f'<div role="row" style="height: 28px; display: flex; align-items: center; gap: 10px; padding: 0 10px; border-bottom: 1px solid {LINE2}; font-size: 13px; {"background: " + ZEBRA if i % 2 else ""}"><span style="width: 60px; color: {INK2}">{f}</span><span style="flex: 1; color: {INK2}; white-space: nowrap; overflow: hidden; text-overflow: ellipsis">{m}</span><b>{v}</b></div>'
                   for i, (f, v, m) in enumerate([("15/12", "$3.950", "Aumento del grupo, 8,2 %"), ("08/11", "$3.650", "Aumento por proveedor, 7,4 %"), ("12/10", "$3.400", "Compra a Distribuidora Sur")]))
    grupo = "".join(f'<div role="row" style="height: 28px; display: flex; align-items: center; gap: 10px; padding: 0 10px; border-bottom: 1px solid {LINE2}; font-size: 13px; {st}"><span style="flex: 1; white-space: nowrap; overflow: hidden; text-overflow: ellipsis">{n}</span><b>$3.950</b></div>'
                    for n, st in (("Coca-Cola 2,25 L", f"background: {SEL}; font-weight: 700"), ("Coca-Cola Zero 2,25 L", ""), ("Sprite 2,25 L", f"background: {ZEBRA}")))
    col1 = f"""<div style="display: flex; flex-direction: column; gap: 8px; min-width: 0">{sec("Datos")}
<div style="display: flex">{field("Nombre", "Coca-Cola 2,25 L", fid="nombre")}</div>
<div style="display: flex; gap: 8px">{field("Marca", "Coca-Cola", fid="marca")}{field("Contenido neto", "2250", suffix="ml", fid="neto")}</div>
<div style="display: flex; gap: 8px">{field("Categoría", "Gaseosas", fid="cat")}{field("Rubro", "Almacén", fid="rubro")}</div>
<div style="display: flex; gap: 8px">{field("Proveedor", "Distribuidora Sur", fid="prov")}{field("Referencia", "1042", fid="ref")}</div>
<div style="display: flex; gap: 8px">{field("Se vende", "Por unidad", fid="tipo")}{field("Stock", "18", suffix="u.", fid="stock")}</div>
<div style="display: flex">{field("Nota de vencimiento", "Lote nuevo vence 02/2027", fid="nota")}</div>
<div style="display: flex; align-items: center; gap: 10px; margin-top: 2px"><div style="flex: none; width: 52px; height: 52px; border: 1px dashed {LINE}; border-radius: 3px; display: flex; align-items: center; justify-content: center; color: {INK2}">{icon("image", 22)}</div>{btn("Subir foto", "sec", None, 30)}<span style="font-size: 12px; color: {INK2}">Sin foto todavía.</span></div></div>"""
    col2 = f"""<div style="display: flex; flex-direction: column; gap: 8px; min-width: 0">{sec("Precio")}
<div style="background: {BK}; color: #fff; border-radius: 3px; padding: 8px 12px; display: flex; align-items: center; gap: 10px"><div style="flex: 1"><div style="font-size: 12px; color: #D5D8DE">Precio de venta</div><div style="font-size: 32px; font-weight: 800; letter-spacing: -0.03em; line-height: 1.05; color: {OR}">$3.950</div></div><span style="font-size: 12px; text-align: right; color: #D5D8DE">Cambió el 15/12<br>hace 7 días</span></div>
<div style="display: flex; gap: 8px">{field("Costo", "2.480", suffix="$", fid="costo")}{field("Impuestos", "+ IVA 21 %", fid="iva")}{field("Margen", "30", suffix="%", fid="margen")}</div>
<div style="font-size: 12.5px"><b>Costo final $3.000,80 · Ganás $949,20 (31,6&nbsp;%)</b><br><span style="color: {INK2}">El precio calculado se redondea hacia arriba a $50.</span></div>
{sec("Grupo de precio · Coca-Cola 2,25 L")}
<div role="table" aria-label="Productos del grupo" style="border: 1px solid {LINE}; border-radius: 3px; overflow: hidden">{grupo}</div>
<div style="font-size: 12.5px; color: {INK2}">Cambiar el precio o el costo cambia los 3. <a href="#" style="color: {INK}; font-weight: 700">Abrir el grupo</a></div>
{sec("Historial del precio")}
<div role="table" aria-label="Historial" style="border: 1px solid {LINE}; border-radius: 3px; overflow: hidden">{hist}</div></div>"""
    codes = f"""{sec("Códigos de barras y packs")}
<div style="display: flex; gap: 8px">{field("Código", "7790895000997", flex="2", fid="c1")}{field("Unidades", "1", fid="u1")}{field("Precio pack", "", fid="p1")}</div>
<div style="display: flex; gap: 8px">{field("", "7790895001000", flex="2", fid="c2")}{field("", "6", fid="u2")}{field("", "22.500", suffix="$", fid="p2")}</div>
<div style="display: flex; gap: 8px">{field("", "", flex="2", fid="c3")}{field("", "", fid="u3")}{field("", "", fid="p3")}</div>"""
    ventas = f"""{sec("Últimos 30 días")}
<div style="display: flex; gap: 18px; font-size: 12.5px; color: {INK2}"><span><b style="display: block; font-size: 18px; color: {INK}">142</b>unidades</span><span><b style="display: block; font-size: 18px; color: {INK}">$548.300</b>vendido</span><span><b style="display: block; font-size: 18px; color: {INK}">$131.900</b>ganancia</span></div>
<div style="font-size: 12.5px; color: {INK2}">Lo ve solo el Dueño.</div>"""
    if wide:
        cols = f'{col1}{col2}<div style="display: flex; flex-direction: column; gap: 8px; min-width: 0">{codes}<span style="height: 4px"></span>{ventas}</div>'
        grid = "repeat(3, minmax(0, 1fr))"
    else:
        cols = f'{col1[:-6]}</div>{col2[:-6]}<span style="height: 0"></span>{codes}</div>'
        grid = "repeat(2, minmax(0, 1fr))"
        # en 1024 los códigos van bajo el precio y se saca el historial detallado
        cols = col1[:-6] + codes + "</div>" + col2
    body = f"""<div style="flex: 1; min-width: 0; display: flex; flex-direction: column">
{strip("Productos", w, crumbs)}
<div style="flex: none; display: flex; align-items: center; gap: 8px; padding: 10px 14px; border-bottom: 1px solid {LINE2}">
{btn("Anterior", "sec", None, 34)}{btn("Siguiente", "sec", None, 34)}
<h1 style="margin: 0 4px; font-size: 20px; font-weight: 800; letter-spacing: -0.01em; white-space: nowrap; overflow: hidden; text-overflow: ellipsis">Coca-Cola 2,25 L</h1>
<span style="flex: 1"></span>
<label style="width: {260 if wide else 170}px; height: 34px; border: 1px solid {LINE}; border-radius: 3px; display: flex; align-items: center; gap: 8px; padding: 0 10px">{icon("search", 15, INK2)}<input id="buscar" aria-label="Buscar otro producto" placeholder="Buscar otro" style="border: 0; outline: 0; width: 100%"></label>
{btn("Etiqueta", "sec", "printer")}{btn("Dar de baja", "danger")}{obtn("Guardar")}</div>
<div style="flex: 1; min-height: 0; display: grid; grid-template-columns: {grid}; gap: 20px; padding: 12px 14px; align-content: start">{cols}</div>
</div>"""
    return page(f"{NAME} · Ficha de producto · {w}", w, body, BG, INK)


SCREENS = [("Caja", caja_page), ("Cobro", cobro), ("Ficha", ficha)]
