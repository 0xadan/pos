"""Fase 2 · Sistema: tokens, componentes base y navegación (dirección A1, azul y amarillo)."""
from common import *
from a import NAVY, NAVY2, BG, SURF, LINE, INK, INK2, YEL, YEL2, RED, GREEN, RUB, chip, btn, field, rail

NAME = "Sistema"
IDEA = "los colores, las letras y las piezas con las que se arman todas las pantallas"
AMB, BORDE, SEL, INFO = "#8A4B00", "#8793A3", "#E3ECF8", "#F2F6FC"
W = 1366


def panel(t, inner, flex="1", extra=""):
    return (f'<section style="flex: {flex}; min-width: 0; background: {SURF}; border: 1px solid {LINE}; border-radius: 8px; padding: 14px 16px; display: flex; flex-direction: column; gap: 10px; {extra}">'
            f'<h2 style="margin: 0; font-size: 15px; font-weight: 800">{t}</h2>{inner}</section>')


def nota(t):
    return f'<p style="margin: 0; font-size: 12.5px; color: {INK2}">{t}</p>'


def lab(t):
    return f'<span style="font-size: 11.5px; color: {INK2}; white-space: nowrap">{t}</span>'


def board(title, sub, rows, h):
    body = (f'<div style="flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 12px; padding: 20px">'
            f'<header style="display: flex; align-items: baseline; gap: 12px"><h1 style="margin: 0; font-size: 22px; font-weight: 800; letter-spacing: -0.01em">{title}</h1><span style="font-size: 13.5px; color: {INK2}">{sub}</span></header>{rows}</div>')
    return page(f"Sistema · {title}", W, body, BG, INK, h=h)


def row(*panels, flex="none"):
    return f'<div style="flex: {flex}; min-height: 0; display: flex; gap: 12px">{"".join(panels)}</div>'


def sw(color, name, use, dark=False, border=False):
    bd = f"border: 1px solid {LINE};" if border else ""
    return (f'<div style="display: flex; align-items: center; gap: 10px"><span style="flex: none; width: 44px; height: 34px; border-radius: 6px; background: {color}; {bd}"></span>'
            f'<span style="min-width: 0"><b style="display: block; font-size: 13px">{name} <span style="font-weight: 400; color: {INK2}">{color}</span></b><span style="display: block; font-size: 12px; color: {INK2}">{use}</span></span></div>')


def tokens(w):
    col = lambda *x: f'<div style="display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 10px 16px">{"".join(x)}</div>'
    marca = col(sw(NAVY, "Azul", "Menú, botón principal, encabezados de sección, foco"), sw(NAVY2, "Azul oscuro", "Texto sobre amarillo, borde de ventanas"),
                sw(YEL, "Amarillo", "Solo el total, el precio y dónde estás en el menú"), sw(YEL2, "Amarillo claro", "Reservado: fondo de un precio recién cambiado"),
                sw(SEL, "Azul claro", "Renglón elegido o último escaneado", border=True), sw(INFO, "Azul muy claro", "Fondo de avisos informativos", border=True))
    neutros = col(sw(BG, "Fondo", "Detrás de los paneles", border=True), sw(SURF, "Superficie", "Paneles, tablas, campos", border=True),
                  sw(LINE, "Línea", "Borde de paneles y renglones"), sw(BORDE, "Borde de control", "Campos y botones (contraste 3:1)"),
                  sw(INK, "Tinta", "Texto principal"), sw(INK2, "Tinta suave", "Texto secundario, rótulos"))
    estados = col(sw(GREEN, "Listo", "Cobrado, guardado, facturado"), sw(AMB, "Atención", "Sin facturar, por vencer, en trámite"),
                  sw(RED, "Error", "Falló, rechazado, dar de baja"), sw("#5B6573", "Apagado", "Sin internet, función apagada"))
    rub = "".join(f'<div style="display: flex; align-items: center; gap: 8px">{chip(r, 22)}<b style="font-size: 13px">{r}</b>{lab(c)}</div>' for r, c in RUB.items())
    escala = "".join(f'<div style="display: flex; align-items: baseline; gap: 12px; border-bottom: 1px solid #E6EAF0; padding: 3px 0"><span style="width: 150px; flex: none; font-size: 12px; color: {INK2}">{n}</span><span style="font-size: {px}px; font-weight: {wt}; letter-spacing: {ls}; line-height: 1.15; white-space: nowrap">{ej}</span></div>'
                     for n, px, wt, ls, ej in (("Total · 44 / 900", 44, 900, "-0.03em", "$30.632,50"), ("Precio · 32 / 900", 32, 900, "-0.03em", "$3.950"), ("Título de pantalla · 19 / 800", 19, 800, "-0.01em", "Productos"),
                                               ("Título de panel · 16 / 800", 16, 800, "0", "Parte 2 · Transferencia"), ("Texto · 14 / 400 a 700", 14, 500, "0", "Yerba Playadito 1 kg"), ("Control · 13,5 / 600", 13.5, 600, "0", "Consultar precio"),
                                               ("Rótulo y detalle · 12,5 / 400 a 600", 12.5, 500, "0", "$14.900 el kilo · cambió hace 5 días"), ("Encabezado de tabla · 11,5 / 700", 11.5, 700, "0", "Cantidad · Producto · Importe")))
    esp = "".join(f'<div style="display: flex; flex-direction: column; align-items: center; gap: 4px"><span style="width: {n}px; height: {n}px; background: {NAVY}; border-radius: 2px"></span>{lab(str(n))}</div>' for n in (4, 8, 12, 16, 24, 32))
    rad = "".join(f'<div style="display: flex; flex-direction: column; align-items: center; gap: 4px"><span style="width: 56px; height: 36px; border: 2px solid {NAVY}; border-radius: {r}px"></span>{lab(t)}</div>' for r, t in ((4, "4 · etiqueta"), (6, "6 · control"), (8, "8 · panel"), (10, "10 · ventana")))
    alt = "".join(f'<div style="display: flex; flex-direction: column; align-items: center; gap: 4px"><span style="width: 64px; height: {hh}px; border: 1px solid {BORDE}; border-radius: 6px; background: #fff"></span>{lab(t)}</div>' for hh, t in ((28, "28 · en renglón"), (34, "34 · campo"), (36, "36 · botón"), (40, "40 · código"), (62, "62 · cobrar")))
    foco = (f'<div style="display: flex; gap: 20px; align-items: center"><span style="padding: 6px"><span style="display: flex; align-items: center; height: 36px; padding: 0 12px; border-radius: 6px; border: 1px solid {BORDE}; background: #fff; font-weight: 600; font-size: 13.5px; outline: 2px solid {NAVY}; outline-offset: 2px">Sobre claro</span></span>'
            f'<span style="padding: 10px; background: {NAVY}; border-radius: 6px"><span style="display: flex; align-items: center; height: 34px; padding: 0 12px; border-radius: 5px; color: #fff; font-weight: 600; font-size: 13.5px; outline: 2px solid {YEL}; outline-offset: 2px">Sobre azul</span></span></div>')
    rows = (row(panel("Colores de marca", marca + nota("El amarillo no se usa en botones ni avisos: así el total siempre es lo que más se ve.")), panel("Neutros", neutros + nota("Un solo modo: claro. Sin sombras; los paneles se separan con una línea.")))
            + row(panel("Estados", estados + nota("Nunca solo color: cada estado lleva ícono y palabra.")), panel("Rubros", f'<div style="display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 10px 16px">{rub}</div>' + nota("Color más letra. Solo en el ticket y en los productos rápidos.")))
            + row(panel("Letra · Inter, números tabulares", escala, flex="1.25"),
                  f'<div style="flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 12px">'
                  + panel("Espacios", f'<div style="display: flex; gap: 18px; align-items: flex-end">{esp}</div>', flex="none")
                  + panel("Esquinas", f'<div style="display: flex; gap: 18px; align-items: flex-end">{rad}</div>', flex="none")
                  + panel("Alturas", f'<div style="display: flex; gap: 14px; align-items: flex-end">{alt}</div>', flex="none")
                  + panel("Foco y movimiento", foco + nota("El foco siempre se ve: 2 px a 2 px del borde. Cambios de 120 a 160 ms, solo color y opacidad; sin animaciones si el sistema pide reducirlas."), flex="none") + '</div>'))
    return board("Colores, letra y medidas", "Las reglas base de todas las pantallas", rows, 1080)


def st(label, el):
    return f'<div style="display: flex; flex-direction: column; gap: 4px; align-items: flex-start">{el}{lab(label)}</div>'


def componentes1(w):
    def fila(kind, text, ic=None):
        hov = {"pri": "background: #1B4279", "sec": f"background: {INFO}", "ghost": f"background: {SEL}", "danger": "background: #FBEDEC"}[kind]
        return (f'<div style="display: flex; gap: 18px; align-items: flex-start">{st("Normal", btn(text, kind, ic))}{st("Con el mouse encima", btn(text, kind, ic, extra=hov))}'
                f'{st("Con foco", btn(text, kind, ic, extra=f"outline: 2px solid {NAVY}; outline-offset: 2px"))}{st("Deshabilitado", btn(text, kind, ic, extra="opacity: .45; cursor: default"))}</div>')
    botones = (fila("pri", "Guardar", "check") + fila("sec", "Consultar precio", "tag") + fila("ghost", "No, gracias") + fila("danger", "Dar de baja")
               + nota("Un solo botón principal por pantalla o ventana. Los atajos no se escriben en el botón: aparecen al mantener Alt o en la ayuda."))
    cobrar = (f'<div style="display: flex; gap: 16px 20px; align-items: flex-end; flex-wrap: wrap">'
              + st("Cobrar: único botón grande", f'<button type="button" style="height: 62px; padding: 0 28px; border-radius: 8px; border: 0; background: {NAVY}; color: #fff; font-size: 22px; font-weight: 800">Cobrar</button>')
              + st("Solo ícono: siempre con nombre al pasar el mouse", f'<span style="display: flex; gap: 6px; align-items: center"><button type="button" aria-label="Sumar uno" style="width: 28px; height: 28px; border-radius: 5px; border: 1px solid {BORDE}; background: #fff; display: flex; align-items: center; justify-content: center">{icon("plus", 14)}</button><span role="tooltip" style="background: {INK}; color: #fff; font-size: 12px; padding: 3px 7px; border-radius: 4px">Sumar uno</span></span>')
              + st("Con menú", btn("Más", "sec", "down"))
              + st("Agregar a una lista", f'<button type="button" style="height: 40px; padding: 0 16px; border-radius: 6px; border: 1.5px dashed {NAVY}; background: transparent; color: {NAVY}; font-weight: 700; font-size: 13.5px; display: flex; align-items: center; gap: 6px">{icon("plus", 16)}Agregar otro pago</button>') + '</div>')
    def campo(label, val, extra="", msg="", suf="", ph=""):
        m = f'<span style="display: flex; align-items: center; gap: 4px; font-size: 12px; font-weight: 600; color: {RED}">{icon("alert", 13)}{msg}</span>' if msg else ""
        s = f'<span style="color: {INK2}; font-size: 12.5px">{suf}</span>' if suf else ""
        return (f'<label style="width: 190px; display: flex; flex-direction: column; gap: 3px"><span style="font-size: 12px; font-weight: 600; color: {INK2}">{label}</span>'
                f'<span style="height: 34px; border: 1px solid {BORDE}; border-radius: 6px; background: #fff; display: flex; align-items: center; gap: 6px; padding: 0 10px; {extra}"><input value="{val}" placeholder="{ph}" style="border: 0; outline: 0; background: transparent; width: 100%; min-width: 0; font-weight: 500">{s}</span>{m}</label>')
    campos = (f'<div style="display: flex; gap: 16px; flex-wrap: wrap; align-items: flex-start">'
              + campo("Normal", "Coca-Cola") + campo("Con foco", "Coca-Cola", f"border: 2px solid {NAVY}; padding: 0 9px") + campo("Con error", "abc", f"border: 2px solid {RED}; padding: 0 9px", "Escribí solo números.")
              + campo("Deshabilitado", "1042", f"background: {BG}; color: {INK2}") + campo("Con unidad", "2.480", suf="$") + campo("Vacío con ayuda", "", ph="Ej.: 7790895000997") + '</div>'
              + nota("El rótulo va siempre arriba y a la vista. El error se explica debajo, en una frase, y dice cómo arreglarlo. Enter confirma y Esc cierra."))
    codigo = (f'<label style="height: 40px; width: 380px; border: 2px solid {NAVY}; border-radius: 6px; background: #fff; display: flex; align-items: center; gap: 8px; padding: 0 10px">{icon("barcode", 18, NAVY)}<input aria-label="Código" placeholder="Escaneá o escribí un código" style="border: 0; outline: 0; width: 100%; font-size: 15px; font-weight: 600"></label>')
    buscar = (f'<label style="height: 36px; width: 260px; border: 1px solid {BORDE}; border-radius: 6px; background: #fff; display: flex; align-items: center; gap: 8px; padding: 0 10px">{icon("search", 16, INK2)}<input aria-label="Buscar" placeholder="Buscar por nombre o código" style="border: 0; outline: 0; width: 100%"></label>')
    select = (f'<span style="height: 34px; width: 190px; border: 1px solid {BORDE}; border-radius: 6px; background: #fff; display: flex; align-items: center; padding: 0 10px; font-weight: 500">Gaseosas<span style="flex: 1"></span>{icon("down", 15, INK2)}</span>')
    pin = (f'<span style="display: flex; gap: 6px">' + "".join(f'<span style="width: 34px; height: 40px; border: {"2px solid " + NAVY if i == 2 else "1px solid " + BORDE}; border-radius: 6px; background: #fff; display: flex; align-items: center; justify-content: center; font-size: 22px; font-weight: 800">{"•" if i < 2 else ""}</span>' for i in range(4)) + '</span>')
    especiales = f'<div style="display: flex; gap: 20px; align-items: flex-end; flex-wrap: wrap">{st("Código de la caja: siempre con foco", codigo)}{st("Buscador", buscar)}{st("Lista para elegir", select)}{st("PIN del Dueño, con el teclado", pin)}</div>'
    def radio(t, on):
        d = f"border: 5px solid {NAVY}" if on else f"border: 1.5px solid {BORDE}"
        return f'<label style="display: flex; align-items: center; gap: 8px; font-size: 13.5px"><span style="width: 16px; height: 16px; border-radius: 50%; {d}"></span>{t}</label>'
    def check(t, on):
        b = (f'<span style="width: 16px; height: 16px; border-radius: 3px; background: {NAVY}; color: #fff; display: flex; align-items: center; justify-content: center">{icon("check", 12, "#fff", 3)}</span>' if on
             else f'<span style="width: 16px; height: 16px; border-radius: 3px; border: 1.5px solid {BORDE}; background: #fff"></span>')
        return f'<label style="display: flex; align-items: center; gap: 8px; font-size: 13.5px">{b}{t}</label>'
    seg = "".join(f'<button type="button" aria-pressed="{"true" if i == 1 else "false"}" style="height: 36px; padding: 0 12px; border: 1px solid {NAVY if i == 1 else BORDE}; margin-left: -1px; font-weight: 600; font-size: 13.5px; background: {NAVY if i == 1 else "#fff"}; color: {"#fff" if i == 1 else INK}">{t}</button>' for i, t in enumerate(("Efectivo", "Transferencia", "QR", "Tarjeta", "Fiado")))
    llave = lambda on: (f'<span role="switch" aria-checked="{"true" if on else "false"}" style="width: 36px; height: 20px; border-radius: 10px; background: {NAVY if on else "#fff"}; border: 1.5px solid {NAVY if on else BORDE}; display: flex; align-items: center; padding: 0 2px; justify-content: {"flex-end" if on else "flex-start"}"><span style="width: 13px; height: 13px; border-radius: 50%; background: {"#fff" if on else BORDE}"></span></span>')
    eleccion = (f'<div style="display: flex; gap: 28px; align-items: flex-start; flex-wrap: wrap">'
                + st("Una entre pocas, a la vista", f'<div role="group" style="display: flex; padding-left: 1px">{seg}</div>')
                + st("Una entre varias, con detalle", f'<div style="display: flex; flex-direction: column; gap: 6px">{radio("Mercado Pago · Local", True)}{radio("Mercado Pago · Verdulería", False)}</div>')
                + st("Sí o no", f'<div style="display: flex; flex-direction: column; gap: 6px">{check("Imprimir el ticket", True)}{check("Facturar el efectivo", False)}</div>')
                + st("Prender o apagar una función", f'<div style="display: flex; flex-direction: column; gap: 6px"><span style="display: flex; gap: 8px; align-items: center; font-size: 13.5px">{llave(True)}Fiado <b>prendido</b></span><span style="display: flex; gap: 8px; align-items: center; font-size: 13.5px">{llave(False)}Control de stock <b>apagado</b></span></div>') + '</div>')
    rows = (row(panel("Botones", botones, flex="1.3"), panel("Botones especiales", cobrar))
            + row(panel("Campos", campos)) + row(panel("Campos especiales", especiales)) + row(panel("Elegir", eleccion)))
    return board("Botones y campos", "Controles de 28 a 40 px, pensados para mouse y teclado", rows, 890)


def aviso(kind, titulo, texto, accion=None):
    c, bg, bd, ic = {"info": (NAVY, INFO, "#C9D6EA", "info"), "ok": (GREEN, "#EFF7F1", "#BCD8C6", "check"), "at": (AMB, "#FFF6E5", "#E8CF9B", "alert"),
                     "err": (RED, "#FBEDEC", "#E4B5B1", "alert"), "off": ("#5B6573", "#F1F2F4", "#C9CED6", "wifi"), "apag": ("#5B6573", "#F1F2F4", "#C9CED6", "off")}[kind]
    a = btn(accion, "sec", None, 30) if accion else ""
    return (f'<div role="status" style="display: flex; align-items: center; gap: 10px; padding: 8px 10px; border: 1px solid {bd}; background: {bg}; border-radius: 6px">'
            f'<span style="color: {c}; display: flex">{icon(ic, 18)}</span><span style="flex: 1; min-width: 0; font-size: 13px"><b>{titulo}</b> <span style="color: {INK2}">{texto}</span></span>{a}</div>')


def componentes2(w):
    th = lambda t, st_="flex: 1", srt="": f'<span role="columnheader" style="{st_}; display: flex; align-items: center; gap: 3px">{t}{icon("down", 12) if srt else ""}</span>'
    filas = ""
    for i, (n, r, c, p) in enumerate((("Coca-Cola 2,25 L", "Almacén", "hace 7 días", "$3.950"), ("Yerba Playadito 1 kg", "Almacén", "ayer", "$4.650"), ("Jamón cocido Paladini", "Fiambrería", "hace 5 días", "$14.900/kg"), ("Tomate redondo", "Verdulería", "hoy", "$2.400/kg"))):
        sel = f"background: {SEL}; outline: 2px solid {NAVY}; outline-offset: -2px; font-weight: 700" if i == 1 else ("background: " + INFO if i == 2 else "")
        ck = f'<span style="width: 15px; height: 15px; border-radius: 3px; {"background: " + NAVY if i == 1 else "border: 1.5px solid " + BORDE + "; background: #fff"}; flex: none"></span>'
        filas += (f'<div role="row" style="height: 36px; display: flex; align-items: center; gap: 10px; padding: 0 12px; border-bottom: 1px solid #E6EAF0; {sel}">{ck}<span style="flex: 1; min-width: 0">{n}</span>'
                  f'<span style="width: 90px; color: {INK2}; font-size: 12.5px; font-weight: 400">{r}</span><span style="width: 90px; color: {INK2}; font-size: 12.5px; font-weight: 400">{c}</span><b style="width: 90px; text-align: right">{p}</b></div>')
    tabla = (f'<div role="table" aria-label="Ejemplo de tabla" style="border: 1px solid {LINE}; border-radius: 6px; overflow: hidden">'
             f'<div role="row" style="height: 28px; display: flex; align-items: center; gap: 10px; padding: 0 12px; background: {NAVY}; color: #fff; font-size: 11.5px; font-weight: 700"><span style="width: 15px"></span>{th("Producto", srt="1")}{th("Rubro", "width: 90px")}{th("Cambió", "width: 90px")}{th("Precio", "width: 90px; justify-content: flex-end")}</div>{filas}</div>'
             + nota("Renglones de 36 a 38 px. Se ordena tocando el encabezado. El renglón elegido lleva fondo, borde y negrita; el del mouse encima, solo fondo. Números a la derecha."))
    lista = "".join(f'<a href="#" style="display: flex; align-items: center; gap: 8px; height: 46px; padding: 0 10px; text-decoration: none; color: {INK}; border-radius: 5px; {"background: " + SEL + "; border: 1px solid " + NAVY if i == 0 else "border: 1px solid transparent; border-bottom-color: #E6EAF0"}"><span style="flex: 1; min-width: 0"><b style="display: block; font-size: 13.5px">{n}</b><span style="display: block; font-size: 11.5px; color: {INK2}">{d}</span></span><b>{p}</b></a>'
                    for i, (n, d, p) in enumerate((("Marta Giménez", "Debe desde el 02/12 · 3 compras", "$18.400"), ("Jorge Sosa", "Al día · última compra ayer", "$0"), ("Kiosco La Esquina", "Debe desde el 28/11 · 5 compras", "$42.150"))))
    ficha = (f'<h3 style="margin: 0; height: 26px; padding: 0 10px; background: {NAVY}; color: #fff; font-size: 12px; font-weight: 700; display: flex; align-items: center; border-radius: 4px">Precio</h3>'
             f'<div style="background: {YEL}; color: {NAVY2}; border-radius: 6px; padding: 8px 12px"><div style="font-size: 12px; font-weight: 700">Precio de venta</div><div style="font-size: 28px; font-weight: 900; letter-spacing: -0.03em; line-height: 1.1">$3.950</div></div>'
             f'<div style="display: flex; gap: 8px">{field("Costo", "2.480", suffix="$", fid="k1")}{field("Margen", "30", suffix="%", fid="k2")}</div>'
             + nota("Todo a la vista, sin plegables. Cada bloque tiene su banda azul; el dato principal va en amarillo."))
    modal = (f'<div style="background: #7E8CA3; border-radius: 6px; padding: 18px; display: flex; justify-content: center"><div role="dialog" aria-label="Ejemplo de ventana" style="width: 380px; background: #fff; border-radius: 10px; border: 1px solid {NAVY2}; overflow: hidden">'
             f'<div style="height: 44px; background: {NAVY}; color: #fff; display: flex; align-items: center; padding: 0 6px 0 14px"><b style="flex: 1; font-size: 15px">Anular la venta 1.284</b><button type="button" aria-label="Cerrar" style="width: 32px; height: 32px; border: 0; background: transparent; color: #fff; display: flex; align-items: center; justify-content: center">{icon("x", 17)}</button></div>'
             f'<div style="padding: 14px; display: flex; flex-direction: column; gap: 10px"><span style="font-size: 13.5px">Se devuelven <b>$30.632,50</b> y la venta queda anulada. No se puede deshacer.</span>'
             f'<span style="display: flex; align-items: center; gap: 8px; font-size: 12.5px; color: {INK2}">{icon("lock", 16)}Pide el PIN del Dueño y queda registrado.</span>'
             f'<div style="display: flex; gap: 8px; justify-content: flex-end">{btn("Volver", "sec")}{btn("Anular la venta", "pri")}</div></div></div></div>'
             + nota("Título que dice qué pasa, una frase con la consecuencia y el botón con el mismo verbo. Esc cierra. El lector no escribe acá salvo que haya un campo de código."))
    def mi(t, ic=None, extra=""):
        return f'<a href="#" role="menuitem" style="display: flex; align-items: center; gap: 8px; height: 34px; padding: 0 12px; text-decoration: none; color: {INK}; font-size: 13.5px; {extra}">{icon(ic, 16) if ic else ""}{t}</a>'
    menu = (f'<div style="display: flex; gap: 16px; align-items: flex-start"><div>{btn("Caja y turno", "sec", "down")}<div role="menu" style="margin-top: 4px; width: 220px; background: #fff; border: 1px solid {BORDE}; border-radius: 6px; padding: 4px 0">'
            + mi("Retiro de efectivo", "cash") + mi("Ingreso de efectivo", "plus", f"background: {SEL}") + mi("Pago a proveedor", "transfer") + mi("Abrir el cajón", "lock")
            + f'<div style="height: 1px; background: {LINE}; margin: 4px 0"></div>' + mi("Cierre X") + mi("Cierre Z") + f'<div style="height: 1px; background: {LINE}; margin: 4px 0"></div>' + mi("Cambiar de usuario", "user") + '</div></div>'
            + f'<div style="flex: 1">{nota("Agrupa acciones poco frecuentes. Nunca es el único camino a algo de todos los días. Borde, sin sombra. Flechas y Enter para moverse.")}</div></div>')
    avisos = (aviso("info", "Llevando 100 g de queso cremoso: $300 menos.", "Porque lleva jamón cocido.", "Agregar") + aviso("ok", "Venta cobrada.", "Vuelto $1.367,50.") + aviso("at", "1 venta sin facturar.", "ARCA no respondió; se reintenta sola.", "Ver")
              + aviso("err", "No se imprimió el ticket.", "Revisá que la impresora esté prendida.", "Reimprimir") + aviso("off", "Sin internet.", "Efectivo, fiado y medios a mano siguen andando.")
              + nota("Cinco tipos, siempre con ícono, qué pasó y qué se puede hacer. En la caja se muestra de a uno, el más urgente."))
    vacio = (f'<div style="border: 1px dashed {BORDE}; border-radius: 6px; padding: 22px 16px; display: flex; flex-direction: column; align-items: center; gap: 8px; text-align: center"><span style="color: {INK2}">{icon("barcode", 30)}</span>'
             f'<b style="font-size: 15px">El ticket está vacío</b><span style="font-size: 13px; color: {INK2}">Escaneá un producto, escribí su código o elegilo de los rápidos.</span></div>'
             + nota("Dice qué falta y cómo empezar. Sin dibujos."))
    etq = (f'<div style="display: flex; gap: 14px; align-items: center; flex-wrap: wrap">{chip("Fiambrería", 20)}'
           f'<span style="display: flex; align-items: center; gap: 6px; height: 28px; padding: 0 10px; border-radius: 14px; background: {SEL}; color: {NAVY}; font-weight: 700; font-size: 12.5px">{icon("barcode", 15)}Modo Escaneo</span>'
           f'<span style="background: {NAVY}; color: #fff; border-radius: 10px; padding: 1px 8px; font-size: 12px; font-weight: 700">2 nuevos</span>'
           f'<span style="display: flex; align-items: center; gap: 3px; color: {GREEN}; font-weight: 700; font-size: 12.5px">{icon("check", 14)}Facturado</span>'
           f'<span style="display: flex; align-items: center; gap: 3px; color: {AMB}; font-weight: 700; font-size: 12.5px">{icon("alert", 14)}En trámite</span>'
           f'<span style="border: 1.5px solid {NAVY}; color: {NAVY}; border-radius: 4px; padding: 0 6px; font-size: 11px; font-weight: 800; letter-spacing: .04em">NUEVO</span>'
           f'<kbd style="font-family: inherit; background: {INK}; color: #fff; border-radius: 4px; padding: 1px 6px; font-size: 11.5px; font-weight: 700">W</kbd></div>'
           + nota("Rubro, modo del teclado, contador, estados, la marca «NUEVO» de este lienzo para lo que el sistema todavía no hace, y la etiqueta de tecla que aparece al mantener Alt."))
    rows = (row(panel("Tabla", tabla, flex="1.4"), panel("Lista", lista + nota("Para elegir uno y ver su ficha al lado. Dos renglones: nombre y un detalle.")))
            + row(panel("Ficha", ficha), panel("Ventana", modal, flex="1.3"))
            + row(panel("Avisos", avisos, flex="1.4"), f'<div style="flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 12px">' + panel("Estado vacío", vacio, flex="none") + panel("Etiquetas", etq, flex="none") + '</div>')
            + row(panel("Menú", menu)))
    return board("Tablas, fichas, ventanas y avisos", "Las piezas con las que se arma cada pantalla", rows, 1480)


def navegacion(w):
    grupos = (("Caja", "Hoy"), ("Productos", "Ofertas", "Etiquetas"), ("Clientes", "Compras"), ("Cobros", "Facturas", "Informes"), ("Asistente", "Configuración"))
    items = ""
    for gi, g in enumerate(grupos):
        if gi:
            items += '<div style="height: 1px; background: #2B4A78; margin: 6px 12px"></div>'
        for n in g:
            on = n == "Caja"
            s_ = f"background: {YEL}; color: {NAVY2}; font-weight: 700" if on else "color: #D7E0EE; font-weight: 500"
            badge = '<span style="margin-left: auto; background: #fff; color: #13315C; border-radius: 9px; padding: 0 7px; font-size: 11.5px; font-weight: 700">2</span>' if n == "Cobros" else ('<span style="margin-left: auto; color: #FFD27A; display: flex">' + icon("alert", 15) + '</span>' if n == "Facturas" else "")
            items += f'<a href="#" style="display: flex; align-items: center; height: 32px; padding: 0 12px; border-radius: 5px; text-decoration: none; font-size: 13.5px; {s_}">{n}{badge}</a>'
    riel = (f'<nav aria-label="Principal" style="flex: none; width: 148px; background: {NAVY}; display: flex; flex-direction: column; padding: 12px 8px; gap: 1px">'
            f'<div style="color: #fff; font-weight: 800; font-size: 17px; padding: 2px 12px 10px">El Molino</div>{items}'
            f'<div style="margin-top: auto; border-top: 1px solid #2B4A78; padding: 10px 12px 2px; color: #D7E0EE; font-size: 12.5px; line-height: 1.4"><div style="font-weight: 700; color: #fff">Ana · Cajero</div>Turno desde las 08:02</div></nav>')
    kbd = lambda k: f'<kbd style="font-family: inherit; background: {INK}; color: #fff; border-radius: 4px; padding: 1px 6px; font-size: 11.5px; font-weight: 700; white-space: nowrap">{k}</kbd>'
    def conk(b, k):
        return f'<span style="position: relative; display: flex">{b}<span style="position: absolute; top: -9px; right: -6px">{kbd(k)}</span></span>'
    alt = (f'<div style="display: flex; gap: 14px; flex-wrap: wrap; padding-top: 8px">{conk(btn("Buscar", "sec", "search"), "A")}{conk(btn("Consultar precio", "sec", "tag"), "V")}{conk(btn("Cliente", "sec", "user"), "W")}{conk(btn("En espera · 2", "sec", "pause"), "Q")}'
           f'{conk(btn("Descuento o recargo", "sec", "percent"), "D · E")}{conk(btn("Cobrar", "pri"), "Espacio")}</div>'
           + nota("Los botones no llevan la tecla escrita. Al mantener Alt aparece sobre cada uno; «Teclas» en el encabezado (o la H) abre la lista completa. Las teclas son las de hoy: no cambia ninguna."))
    def modo(n, ic, t, on=False):
        return (f'<div style="flex: 1; border: {"2px solid " + NAVY if on else "1px solid " + LINE}; border-radius: 6px; padding: 8px 10px"><span style="display: flex; align-items: center; gap: 6px; font-weight: 700; font-size: 13px; color: {NAVY}">{icon(ic, 15)}{n}</span><span style="font-size: 12.5px; color: {INK2}">{t}</span></div>')
    modos = (f'<div style="display: flex; gap: 8px">{modo("Modo Escaneo", "barcode", "Las letras son atajos. El lector agrega al ticket.", True)}{modo("Modo Búsqueda", "search", "Las letras escriben. El lector agrega al ticket.")}{modo("Ventana abierta", "lock", "El lector llena el campo de código si hay uno; si no, espera.")}</div>'
             + nota("El modo se ve siempre en el encabezado de la caja, con ícono y nombre. Al cerrar cualquier ventana el foco vuelve al campo de código."))
    enc = (f'<div style="border: 1px solid {LINE}; border-radius: 6px; height: 48px; display: flex; align-items: center; gap: 12px; padding: 0 12px"><b style="font-size: 17px">Productos</b>'
           f'<span style="height: 48px; display: flex; align-items: center; border-bottom: 3px solid {NAVY}; font-weight: 700; font-size: 13px; white-space: nowrap">Productos · 1.248</span><span style="font-size: 13px; color: {INK2}; white-space: nowrap">Grupos de precio · 14</span><span style="font-size: 13px; color: {INK2}; white-space: nowrap">Categorías y rubros</span>'
           f'<span style="flex: 1"></span>{btn("Nuevo producto", "pri", "plus", 30)}</div>'
           + nota("Cada pantalla: título, sus pestañas, y a la derecha las acciones (la principal, última). Nada de menús dentro de menús."))
    orden = (f'<ol style="margin: 0; padding-left: 18px; font-size: 13px; display: flex; flex-direction: column; gap: 3px"><li><b>Código</b> (la caja siempre arranca acá)</li><li>Acciones del ticket</li><li>Ticket, con flechas arriba y abajo</li><li>Cobrar</li><li>Productos rápidos</li><li>Menú de la izquierda</li></ol>'
             + nota("Tab recorre en este orden. Enter confirma, Esc cierra y vuelve al código."))
    donde = (f'<ul style="margin: 0; padding-left: 18px; font-size: 13px; display: flex; flex-direction: column; gap: 3px"><li><b>En el menú</b>: un número o un ícono al lado de la sección que necesita atención.</li><li><b>En el encabezado de la caja</b>: lo que traba una venta (sin facturar, sin internet, impresora).</li><li><b>Sobre el total</b>: sugerencias de ofertas, de a una.</li></ul>')
    cont = (f'<div style="flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 12px; padding: 16px">'
            f'<header style="display: flex; align-items: baseline; gap: 12px"><h1 style="margin: 0; font-size: 22px; font-weight: 800">Navegación</h1><span style="font-size: 13.5px; color: {INK2}">Cómo se llega a cada cosa con mouse y con teclado</span></header>'
            + row(panel("Menú de la izquierda", nota("Siempre a la vista, 148 px (124 en pantallas de 1024). Doce secciones en cinco grupos: vender, lo que se vende, la gente, la plata y los papeles, el sistema. Amarillo marca dónde estás. Cada usuario ve solo las secciones que puede usar.")), panel("Encabezado de pantalla", enc, flex="2.2"))
            + row(panel("Teclas a la vista con Alt", alt, flex="1.6"), panel("Orden del foco en la caja", orden))
            + row(panel("Modos del teclado", modos, flex="1.6"), panel("Dónde aparecen los avisos", donde)) + '</div>')
    return page("Sistema · Navegación", W, riel + cont, BG, INK, h=650)


SCREENS = [("Tokens", tokens, 1080), ("Botones y campos", componentes1, 890), ("Piezas", componentes2, 1480), ("Navegacion", navegacion, 650)]
