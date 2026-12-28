"""Láminas de las propuestas aprobadas el 2026-12-25 (0127, 0128, 0129, 0130, 0131, 0135 y 0138).

Reusa las piezas del lienzo «POS desde cero» (../src) sin tocarlas y escribe un HTML autocontenido
por lámina en esta carpeta, a 1366×768. Uso: python3 gen.py
"""
import base64, os, re, sys
sys.dont_write_bytecode = True
AQUI = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.join(os.path.dirname(AQUI), "src"))

from common import *
from a import NAVY, NAVY2, BG, SURF, LINE, INK, INK2, YEL, RED, GREEN, chip, btn, field, rail, header
from sistema import aviso, AMB, BORDE, SEL, INFO
from caja import caja_body, con_modal, modal, seg, nota, anot, big, quick_row, kbd, NUEVO, ROW, SP
from cobro import acobrar, espera_box, ficha, simple, pastilla, A_MANO, CANCELAR, RECARGO, blanco
from gestion import tabs, panel, sec, tabla, kv, sel, check, cb, buscar, estado, fila
from caja import ibtn
import clientes, productos

W, H = 1366, 768
FUENTE = "/home/arod/Projects/pos/frontend/node_modules/@fontsource-variable/inter/files/inter-latin-wght-normal.woff2"
_B64 = base64.b64encode(open(FUENTE, "rb").read()).decode()
FACE = ("<style>@font-face{font-family:Inter;font-style:normal;font-weight:100 900;font-display:block;"
        f"src:url(data:font/woff2;base64,{_B64}) format('woff2')}}</style>")
LAMINAS = []


def emitir(nombre, titulo, body):
    html = page(titulo, W, body, BG, INK, h=H)
    html = re.sub(r"</?x-dc>|</?helmet>", "", html.replace('<script src="./support.js"></script>', ""))
    html = re.sub(r"<script type=\"text/x-dc\".*?</script>", "", html, flags=re.S)
    html = re.sub(r'<link rel="stylesheet" href="https://fonts[^>]*>', FACE, html)
    assert "http" not in html.replace("http://www.w3.org", ""), nombre
    open(os.path.join(AQUI, nombre + ".html"), "w").write(html)
    LAMINAS.append(nombre)


# ------------------------------------------------------------------ piezas armadas con las del lienzo
TAG = f'<span style="flex: none; border: 1px solid {NAVY}; color: {NAVY}; background: #fff; border-radius: 4px; padding: 0 6px; font-size: 12px; font-weight: 700; white-space: nowrap">Oferta</span>'


def av(kind, titulo, texto, botones=(), cerrar=False, ic=None, nuevo=True, abajo=""):
    """El aviso del lienzo (sistema.aviso) con más de un botón, X para cerrar e ícono a elección."""
    c, bg, bd, i0 = {"info": (NAVY, INFO, "#C9D6EA", "info"), "ok": (GREEN, "#EFF7F1", "#BCD8C6", "check"), "at": (AMB, "#FFF6E5", "#E8CF9B", "alert")}[kind]
    bs = "".join(btn(b, "sec", None, 30) for b in botones)
    x = (f'<button type="button" aria-label="Cerrar el aviso" title="Cerrar el aviso" style="width: 30px; height: 30px; flex: none; border: 0; border-radius: 6px; background: transparent; color: {INK2}; display: flex; align-items: center; justify-content: center">{icon("x", 16)}</button>' if cerrar else "")
    ab = f'<span style="display: flex; flex-direction: column; align-items: flex-start; gap: 6px; margin-top: 6px">{abajo}</span>' if abajo else ""
    return (f'<div role="status" style="display: flex; align-items: center; gap: 10px; padding: 8px 10px; border: 1px solid {bd}; background: {bg}; border-radius: 6px">'
            f'<span style="color: {c}; display: flex">{icon(ic or i0, 18)}</span><span style="flex: 1; min-width: 0; font-size: 13px"><b>{titulo}</b> <span style="color: {INK2}">{texto}</span>{ab}</span>{NUEVO if nuevo else ""}{bs}{x}</div>')


VACIO = (f'<div style="height: 100%; display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 10px; text-align: center; padding: 0 24px; color: {INK2}">'
         f'<span>{icon("barcode", 30)}</span><div style="font-size: 13.5px">Escaneá un producto para empezar la próxima venta.</div></div>')
OTRO = TICKET[2:5]           # el ticket del cliente siguiente
OTRO_TOTAL = "$8.982,50"


def caja_vacia(aviso_html, espera=3):
    return caja_body(W, estado="vacio", centro=VACIO, aviso_html=aviso_html, total="$0").replace("En espera · 2", f"En espera · {espera}")


def con_nota(aviso_html, t):
    return aviso_html + '<div style="height: 6px"></div>' + anot(t)


def G13(active, tabs_html, content, modal_html=None, quien="Carlos · Dueño"):
    """gestion.G a 1366×768, sin zoom."""
    r = rail(active, W, "Dueño" in quien).replace("Ana · Cajero", quien).replace("Turno desde las 08:02", "Turno de Ana desde las 08:02" if "Dueño" in quien else "Turno desde las 08:02")
    tapa = f'<div style="position: absolute; inset: 0; background: rgba(20, 32, 46, .55); display: flex; align-items: center; justify-content: center; gap: 24px">{modal_html}</div>' if modal_html else ""
    return (f'{r}<div style="flex: 1; min-width: 0; display: flex; flex-direction: column; position: relative">{header(active, tabs_html)}'
            f'<div style="flex: 1; min-height: 0; display: flex; gap: 12px; padding: 12px">{content}</div>{tapa}</div>')


# ================================================================== 0128 · atender a otro mientras llega
def p0128():
    caja_ = f'<div style="display: flex; align-items: center; gap: 10px">{pastilla("Buscamos hasta las 10:47")}{btn("Revisar ahora", "sec", None, 32)}{SP}{btn(A_MANO, "sec", "lock", 32)}</div>'
    c = (acobrar("A cobrar por transferencia", TOTAL, "elmolino.mp", True)
         + f'<div style="display: flex; align-items: center; gap: 18px; border: 1px solid {LINE}; border-radius: 8px; padding: 16px 18px"><span style="color: {NAVY}">{icon("transfer", 54, sw=1.5)}</span>'
           f'<div style="flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 6px"><b style="font-size: 22px; letter-spacing: -0.01em">Todavía no llegó</b><span style="font-size: 13.5px; color: {INK2}">Que transfiera el monto exacto a <b style="color: {INK}">elmolino.mp</b>.</span></div></div>'
         + caja_
         + nota("Si tarda, podés atender a otro: el ticket queda en espera y te avisamos cuando llegue la transferencia.")
         + anot("El botón nuevo y F3 hacen lo mismo. Se van cuando aparece una transferencia: ahí queda «Confirmar esta transferencia», como hoy. En un pago en partes no se ofrece."))
    body = simple(W, c, None, sub="Transferencia", imprimir=False, volver=f'{icon("pause", 16)}Atender a otro mientras llega{kbd("F3")}', pie_izq=btn(CANCELAR, "danger", None, 40))
    body = body.replace('<button type="button" style="height: 48px;', NUEVO + '<button type="button" style="height: 48px;', 1)
    emitir("0128-1-Espera-transferencia-atender-a-otro", "0128 · Espera de la transferencia con «Atender a otro mientras llega»", body)

    a = av("info", "Ticket en espera.", "Te avisamos cuando llegue la transferencia.", ic="pause", cerrar=True)
    emitir("0128-2-Caja-ticket-en-espera", "0128 · La caja después de dejar el ticket en espera",
           caja_vacia(con_nota(a, "Si la cuenta no tiene «Ver cobros» prendido, dice «Ticket en espera. Cuando te muestre la transferencia, retomalo con Q.» El contador «En espera» sube uno. Si no se pudo dejar en espera, el ticket queda abierto con el motivo a la vista.")))

    t, x = f"Llegaron {TOTAL} por transferencia.", "Coincide con el ticket en espera de las 10:41."
    emitir("0128-3-Aviso-retomar-y-cobrar", "0128 · Aviso con «Retomar y cobrar»",
           caja_vacia(con_nota(av("at", t, x, ["Retomar y cobrar"], cerrar=True), "«Retomar y cobrar» reemplaza a «Retomar ese ticket». Abre directo la lista de transferencias de la cuenta donde entró la plata, con la que llegó ya marcada: se confirma con Enter. Nunca se cobra solo. Si falta un dato (DNI, rubro) o el total cambió, abre el cobro de siempre en Transferencia.")))

    emitir("0128-4-Aviso-con-otro-ticket-abierto", "0128 · Aviso con otro ticket abierto",
           caja_body(W, items=OTRO, total=OTRO_TOTAL, aviso_html=av("at", t, x, ["Dejar este en espera y cobrar"], cerrar=True)).replace("En espera · 2", "En espera · 3").replace(ARTICULOS, "1 artículo · 0,925 kg"))

    dos = "".join(btn(f"Retomar y cobrar el de las {h} · {TOTAL}", "sec", None, 30) for h in ("10:41", "10:52"))
    emitir("0128-5-Aviso-varios-tickets-iguales", "0128 · Aviso con varios tickets del mismo monto",
           caja_vacia(con_nota(av("at", t, "Coincide con los tickets de las 10:41 y las 10:52.", cerrar=True, abajo=dos), "Un botón por ticket, con su hora. Se cobra uno solo: el otro sigue en espera y esa transferencia no se puede volver a elegir."), espera=4))


# ================================================================== 0138 · tickets en espera, con seña
def p0138():
    num = lambda n: (f'<span style="flex: none; width: 22px; height: 22px; border: 1px solid {BORDE}; border-radius: 4px; background: #fff; display: flex; align-items: center; justify-content: center; font-size: 12px; font-weight: 700; color: {INK}">{n}</span>' if n else '<span style="flex: none; width: 22px"></span>')
    marca = f"background: {SEL}; box-shadow: inset 4px 0 0 {NAVY}"
    AW = 306

    def campo(valor="", foco=False):
        b = f"2px solid {NAVY}" if foco else f"1px solid {BORDE}"
        cur = f'<span style="flex: none; width: 1.5px; height: 16px; background: {NAVY}"></span>' if foco else ""
        txt = (f'<span style="font-weight: 500; white-space: nowrap">{valor}</span>{cur}' if (valor or foco) else f'<span style="color: {INK2}; white-space: nowrap; overflow: hidden; text-overflow: ellipsis">campera roja, fue a buscar pan…</span>')
        return (f'<label style="flex: 1; min-width: 0; height: 32px; border: {b}; border-radius: 6px; background: #fff; display: flex; align-items: center; gap: 6px; padding: 0 10px; font-size: 13.5px">'
                f'<span style="flex: none; font-size: 12px; font-weight: 600; color: {INK2}">Seña</span><span role="textbox" aria-label="Seña del ticket" style="flex: 1; min-width: 0; display: flex; align-items: center; gap: 1px; overflow: hidden">{txt}</span></label>')

    def t(n, hora, cli, sena, det, tot, on=False, propio=False, editando=None):
        if propio:
            tit, acc = f"Este ticket · {cli}" if cli else "Este ticket", campo()
        elif editando is not None:
            tit = f"{hora} · {cli or 'Sin cliente'}"
            acc = campo(editando, True) + btn("Guardar la seña", "sec", None, 32)
        else:
            tit = f"{hora} · " + (" · ".join(x for x in (cli, sena) if x) or "Sin cliente")
            acc = btn("Cambiar la seña" if sena else "Poner una seña", "ghost", None, 32, "padding: 0 8px") + btn("Descartar", "danger", None, 32) + btn("Retomar", "sec", None, 32)
        return (f'<div role="option" aria-selected="{"true" if on else "false"}" style="display: flex; align-items: center; gap: 12px; padding: 10px 12px; {ROW}; {marca if on else ""}">{num(n)}'
                f'<span style="flex: 1; min-width: 0"><b style="display: block; white-space: nowrap; overflow: hidden; text-overflow: ellipsis">{tit}</b><span style="display: block; font-size: 12.5px; color: {INK2}; white-space: nowrap; overflow: hidden; text-overflow: ellipsis">{det}</span></span>'
                f'<b style="font-size: 16px; width: 96px; flex: none; text-align: right">{tot}</b><span style="width: {AW}px; flex: none; display: flex; justify-content: flex-end; align-items: center; gap: 8px">{acc}</span></div>')

    def teclas(*ops):
        return f'<div style="display: flex; align-items: center; gap: 14px; font-size: 12.5px; color: {INK2}">' + "".join(f"<span>{o}</span>" for o in ops) + f'{SP}{NUEVO}</div>'
    FL, NU, TB, ES = f'{kbd("↑")} {kbd("↓")} elegir', f'{kbd("1")} a {kbd("9")} retomar ese ticket', f'{kbd("Tab")} escribir la seña', f'{kbd("Esc")} cerrar'
    caja_lista = lambda filas: f'<div role="listbox" aria-label="Tickets" style="border: 1px solid {LINE}; border-radius: 6px">{filas}</div>'
    MW = 900

    # 1 · con productos en el ticket: «Este ticket» marcado, Q y Enter lo guarda
    filas = (t(None, "", "Marta Giménez", "", "11 artículos · Coca-Cola, Yerba y 6 más", TOTAL, True, True)
             + t(1, "10:12", "Jorge Ramírez", "fue a buscar pan", "4 artículos · Yerba, Leche y 2 más", "$12.300") + t(2, "10:27", "", "campera roja", "2 artículos · Pan francés y Queso cremoso", "$5.840"))
    m = modal("Tickets en espera", caja_lista(filas) + teclas(FL, f'{kbd("Enter")} guardar este ticket', NU, TB, ES)
              + nota("La seña es para reconocer el ticket. No sale en el ticket impreso. Al retomar uno, el que tenés abierto pasa a espera solo.")
              + anot("Q abre la ventana con «Este ticket» marcado y el cursor fuera del campo: Q y Enter lo guarda sin seña. Para ponerle una: Q, Tab, escribirla y Enter. Q y un número retoma ese ticket. El botón de abajo dice siempre lo que hace Enter."),
              SP + btn("Cerrar", "sec") + btn("Guardar este ticket en espera", "pri", "pause"), MW, "2 guardados")
    emitir("0138-1-En-espera-con-ticket-abierto", "0138 · Tickets en espera con productos en el ticket", con_modal(W, m, cliente="Marta Giménez · debe $18.400"))

    # 2 · ticket vacío: tres «Sin cliente», dos con seña y uno sin; marcado el último guardado
    tres = lambda on, ed=None: (t(1, "10:12", "", "fue a buscar pan", "4 artículos · Yerba, Leche y 2 más", "$12.300") + t(2, "10:27", "", "", "2 artículos · Pan francés y Queso cremoso", "$5.840", on == 2, editando=ed)
                                + t(3, "10:41", "", "campera roja", "8 artículos · Coca-Cola, Yerba y 6 más", TOTAL, on == 3))
    m = modal("Tickets en espera", caja_lista(tres(3)) + teclas(FL, f'{kbd("Enter")} retomar el marcado', NU, TB, ES)
              + nota("La seña es para reconocer el ticket. No sale en el ticket impreso.")
              + anot("Con el ticket vacío no hay fila «Este ticket»: viene marcado el último guardado y Q y Enter lo retoma. La seña va en lugar de «Sin cliente»; con cliente, al lado del nombre. Sin ninguno guardado: «No hay tickets en espera.»"),
              SP + btn("Cerrar", "sec") + btn("Retomar el de las 10:41", "pri", "check"), MW, "3 guardados")
    emitir("0138-2-En-espera-con-ticket-vacio", "0138 · Tickets en espera con el ticket vacío", con_modal(W, m, estado="vacio", centro=VACIO, total="$0").replace("En espera · 2", "En espera · 3"))

    # 3 · ponerle la seña a uno ya guardado
    m = modal("Tickets en espera", caja_lista(tres(2, "remera azu")) + teclas(f'{kbd("Enter")} guardar la seña', f'{kbd("Esc")} dejarla como estaba')
              + nota("La seña es para reconocer el ticket. No sale en el ticket impreso.")
              + anot("Se llega con el teclado: flechas hasta el ticket y Tab; con el mouse, «Poner una seña» o «Cambiar la seña». Mientras se escribe, los números van a la seña y no retoman nada. Enter la guarda y vuelve a la lista; borrarla toda la quita."),
              SP + btn("Cerrar", "sec") + btn("Guardar la seña", "pri", "check"), MW, "3 guardados")
    emitir("0138-3-En-espera-poner-la-sena", "0138 · Ponerle la seña a un ticket guardado", con_modal(W, m, estado="vacio", centro=VACIO, total="$0").replace("En espera · 2", "En espera · 3"))


# ================================================================== 0129 · «Se acabó»
def p0129():
    res = (("Yerba Playadito 1 kg", "Playadito", "$4.650", "12 en stock", True, 0), ("Yerba Playadito 500 g", "Playadito", "$2.500", "30 en stock", False, 0), ("Yerba Taragüí 1 kg", "Taragüí", "$5.100", "8 en stock", False, 0),
           ("Yerba Taragüí 500 g", "Taragüí", "$2.700", "Sin stock", False, 1), ("Yerba Rosamonte 1 kg", "Rosamonte", "$4.900", "15 en stock", False, 0), ("Yerba CBSé Hierbas 500 g", "CBSé", "Sin precio", "4 en stock", False, 0),
           ("Yerba suelta", "Pesable", "$6.800/kg", "", False, 0))
    def acc(an):
        if an:
            return f'<span style="width: 170px; flex: none; display: flex; align-items: center; justify-content: flex-end; gap: 2px">{estado("Anotado hoy")}{btn("Quitar", "ghost", None, 28, "padding: 0 8px")}</span>'
        return f'<span style="width: 170px; flex: none; display: flex; justify-content: flex-end">{btn("Se acabó", "sec", None, 28, "font-weight: 600")}</span>'
    lst = "".join(f'<div role="option" aria-selected="{"true" if s else "false"}" style="display: flex; align-items: center; gap: 10px; height: 40px; padding: 0 14px; {ROW}; {"background: " + SEL + "; box-shadow: inset 4px 0 0 " + NAVY + "; font-weight: 700" if s else ""}">{chip(rb)}<span style="flex: 1; min-width: 0; white-space: nowrap; overflow: hidden; text-overflow: ellipsis">{n} <span style="color: {INK2}; font-weight: 400; font-size: 12.5px">· {m}</span></span><span style="width: 84px; flex: none; font-size: 12.5px; font-weight: 400; color: {AMB if "Sin" in st_ else INK2}">{st_}</span><b style="width: 84px; flex: none; text-align: right; {"color: " + AMB if "Sin" in p else ""}">{p}</b>{acc(an)}</div>' for (n, m, p, st_, s, an), rb in zip(res, ["Almacén"] * 6 + ["Verdulería"]))
    enc = f'<span style="width: 20px; flex: none"></span><span style="flex: 1">Producto</span><span style="width: 84px; flex: none">Stock</span><span style="width: 84px; flex: none; text-align: right">Precio</span><span style="width: 170px; flex: none; display: flex; justify-content: flex-end">{NUEVO.replace("border: 1.5px solid " + NAVY, "border: 1.5px solid #fff")}</span>'
    c = (f'<div role="listbox" aria-label="Resultados" style="position: absolute; inset: 0; background: #fff; display: flex; flex-direction: column">{lst}'
         f'<div style="padding: 8px 14px; font-size: 12.5px; color: {INK2}">Hay más resultados: escribí más para afinar.</div>'
         f'<div style="padding: 0 14px">{anot("«Se acabó» lo anota para el pedido: no agrega nada al ticket ni saca el cursor de Buscar. Es solo con el mouse, sin tecla. Ya anotado dice «Anotado hoy» (o «Anotado el 24/12») y ofrece «Quitar». No aparece en los genéricos de precio libre.")}</div>{SP}'
         f'<div style="display: flex; align-items: center; gap: 14px; padding: 8px 14px; border-top: 1px solid {LINE}; font-size: 12.5px; color: {INK2}"><span>{kbd("↑")} {kbd("↓")} elegir</span><span>{kbd("Enter")} agregar al ticket</span><span>{kbd("Esc")} volver al ticket</span>{SP}<span>El ticket sigue con sus 8 productos.</span></div></div>')
    emitir("0129-1-Busqueda-se-acabo", "0129 · Búsqueda con «Se acabó» en cada renglón", caja_body(W, modo="Búsqueda", codigo="yerb", centro=c, aviso_html=None, encabezado=enc))

    def consultor(anotado):
        izq = (f'<span style="display: flex; align-items: center; gap: 4px">{estado("Anotado hoy")}{btn("Quitar", "ghost", None, 36, "padding: 0 8px")}</span>' if anotado else btn("Se acabó", "sec")) + NUEVO
        return modal("Consultar precio", f'<label style="height: 40px; border: 2px solid {NAVY}; border-radius: 6px; display: flex; align-items: center; gap: 8px; padding: 0 10px">{icon("barcode", 18, NAVY)}<input aria-label="Código o nombre" value="yerba taragui 500" style="border: 0; outline: 0; width: 100%; font-size: 15px; font-weight: 600"></label>'
                     + f'<div style="display: flex; align-items: center; gap: 8px">{chip("Almacén", 20)}<b style="font-size: 17px">Yerba Taragüí 500 g</b></div>'
                     + big("$2.700", "Precio")
                     + f'<div style="border: 1px solid {LINE}; border-radius: 6px"><div style="display: flex; height: 34px; align-items: center; padding: 0 12px; {ROW}"><span style="flex: 1">Stock</span><b style="color: {AMB}; display: flex; align-items: center; gap: 4px">{icon("alert", 14)}Sin stock</b></div>'
                       f'<div style="display: flex; height: 34px; align-items: center; gap: 8px; padding: 0 12px; {ROW}"><span style="flex: 1">Oferta vigente</span><b>No tiene</b></div>'
                       f'<div style="display: flex; height: 34px; align-items: center; gap: 8px; padding: 0 12px"><span style="flex: 1">Grupo de precio</span><b>No tiene</b></div></div>'
                     + (anot("Ya anotado: dice «Anotado hoy» (o «Anotado el 24/12») y ofrece «Quitar». La marca se va sola al cargar una compra con ese producto o a los 30 días.") if anotado
                        else anot("«Se acabó» lo anota para el pedido y la ventana queda abierta. No pide PIN y lo puede tocar un Cajero. No aparece en los genéricos de precio libre.")),
                     izq + SP + btn("Cerrar", "sec") + btn("Agregar al ticket", "pri", "plus"), 520)
    emitir("0129-2-Consulta-de-precio-se-acabo", "0129 · Consulta de precio con «Se acabó»", con_modal(W, consultor(False)))
    emitir("0129-3-Consulta-de-precio-anotado", "0129 · Consulta de precio con el producto ya anotado", con_modal(W, consultor(True)))


# ================================================================== 0131 · cobro de cuenta con QR y Point
def p0131():
    quien = "Ana · Cajero"
    fondo = f'<div style="flex: 1; min-height: 0; min-width: 0; display: flex; gap: 12px">{clientes.lista()}{clientes.cuenta(cajero=True)}</div>'
    G = lambda m: G13("Clientes", clientes.tk(0), fondo, m, quien=quien)
    fac_ = aviso("ok", "Se factura sola:", "Factura C por $10.000 a nombre de Marta Giménez (DNI 14.552.871).")

    def form(medio):
        imp = tabla([("Compra", None, "l"), ("Debía", 66, "r"), ("Se paga", 66, "r"), ("Queda", 60, "r")], [["28/11 · venta 1.031", "$1.500", "$1.500", "$0"], ["15/12 · venta 1.203", "$4.700", "$4.700", "$0"], ["18/12 · venta 1.251", "$8.300", "$3.800", "$4.500"], ["22/12 · venta 1.284", "$6.900", "—", "$6.900"]], None, 34, "Qué se paga")
        izq = (fila(field("Cuánto paga", "10.000", suffix="$", fid="wq"), btn("Todo: $18.400", "sec", None, 34))
               + f'<div><div style="font-size: 12px; font-weight: 600; color: {INK2}; margin-bottom: 3px">Con qué paga</div>{seg(["Efectivo", "Transferencia", "QR", "Tarjeta"], 2 if medio == "QR" else 3, True)}</div>')
        if medio == "QR":
            izq += (fila(sel("Cuenta que recibe", "Mercado Pago · Local · CUIT 27-18456789-3")) + aviso("info", "El cliente escanea el QR impreso de la caja.", "El monto le aparece solo en el celular.") + fac_)
            n = anot("Si la cuenta no tiene el QR conectado, o no hay internet, todo sigue como hoy: se anota a mano. Con una venta esperando un pago en esa cuenta: «Esa cuenta está esperando otro cobro. Terminá ese primero.»")
        else:
            izq += (f'<div style="display: flex; align-items: center; gap: 8px">{seg(["Con el Point", "A mano"], 0, True)}{NUEVO}</div>' + fila(sel("Terminal", "Point del mostrador · Mercado Pago · Local"))
                    + f'<div style="display: flex; align-items: center; gap: 6px; font-size: 13px; color: {INK2}">{icon("lock", 15)}<span><b style="color: {INK}">En 1 pago, sin recargo.</b> En cuotas se carga «A mano».</span></div>' + fac_)
            n = anot("Con el Point no se piden cuotas, lote ni cupón. «A mano» sigue como hoy, con las cuotas del cupón y sin recargo.")
        der = (sec("Qué se paga, de lo más viejo a lo más nuevo") + imp + kv([("Debe ahora", "$18.400"), ("Paga", "−$10.000"), ("Va a deber", "$8.400")], True))
        return modal("Cobrar a Marta Giménez", f'<div style="display: flex; gap: 16px"><div style="flex: 1.2; min-width: 0; display: flex; flex-direction: column; gap: 10px">{izq}</div><div style="flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 8px">{der}</div></div>' + n,
                     check("Imprimir el comprobante", True) + SP + (btn(A_MANO, "sec", "lock", 32) if medio == "QR" else "") + btn("Volver", "sec") + NUEVO + btn("Cobrar con QR" if medio == "QR" else "Cobrar con el Point", "pri", "qr" if medio == "QR" else "card", 40), 960, "Cobro de cuenta")

    def espera(medio):
        if medio == "QR":
            caja_ = espera_box("qr", "Que escanee el QR de la caja", "Le aparece $10.000 en el celular. Cuando paga, el cobro se registra solo: no hace falta tocar nada.", "Vence en 1:42")
            det = "QR · Mercado Pago · Local"
        else:
            caja_ = espera_box("card", "Pasá la tarjeta por el Point", "Point del mostrador · en 1 pago, sin recargo. Seguí las instrucciones de la terminal.", "Vence en 2:15")
            det = "Tarjeta · Point del mostrador"
        cuerpo = (acobrar("Esperando el pago de Marta Giménez", "$10.000", det, True) + caja_
                  + nota("Mientras espera no se puede cambiar de medio ni de monto. Debe $18.400; al entrar el pago va a deber $8.400.")
                  + anot("Es la misma espera del cobro de una venta. Al aprobarse suena y sale la ventana «Marta Giménez pagó $10.000 · Ahora debe $8.400», que ya existe. Si Mercado Pago no contesta aparece «Ya pagó: cargar a mano». El lector se ignora con sonido de error."))
        return modal("Cobrar a Marta Giménez", cuerpo, btn(CANCELAR, "danger", None, 40) + ficha("espera", "Esperando $10.000") + SP + NUEVO, 780, "Cobro de cuenta · " + ("QR" if medio == "QR" else "Tarjeta con el Point"))

    emitir("0131-1-Cobro-de-cuenta-QR", "0131 · Cobro de cuenta con QR", G(form("QR")))
    emitir("0131-2-Cobro-de-cuenta-espera-QR", "0131 · Cobro de cuenta esperando el QR", G(espera("QR")))
    emitir("0131-3-Cobro-de-cuenta-Point", "0131 · Cobro de cuenta con el Point", G(form("Point")))
    emitir("0131-4-Cobro-de-cuenta-espera-Point", "0131 · Cobro de cuenta esperando el Point", G(espera("Point")))

    m = modal("Cobrar a Marta Giménez", acobrar("A cobrar con QR", "$10.000", "Mercado Pago · Local", True)
              + aviso("err", "El QR venció. No se cobró nada.", "Marta Giménez sigue debiendo $18.400.")
              + anot("Mismo lugar para «Mercado Pago rechazó el pago. No se cobró nada.» y, con el Point, «El Point no responde.» Cobrar de nuevo arma un cobro nuevo: nunca se repite el anterior a ciegas. «Elegir otro medio» vuelve a la ventana del cobro."),
              SP + NUEVO + btn("Elegir otro medio", "sec", None, 40) + btn("Cobrar de nuevo con QR", "pri", "qr", 40), 780, "Cobro de cuenta · QR")
    emitir("0131-5-Cobro-de-cuenta-no-se-cobro", "0131 · Cobro de cuenta vencido o rechazado", G(m))

    a = av("at", "Entró un pago QR de $10.000 de Marta Giménez sin anotar.", "", abajo=f'<span style="display: flex; gap: 8px">{btn("Anotarlo en su cuenta", "sec", None, 30)}{btn("Lo devolví en Mercado Pago", "sec", None, 30)}</span>')
    emitir("0131-6-Caja-pago-que-llego-tarde", "0131 · Aviso de un pago de cuenta que llegó tarde",
           caja_body(W, cliente="Marta Giménez · debe $18.400", aviso_html=con_nota(a, "Aviso fijo: no tiene X, no se va solo ni se pierde al reiniciar. Sale cuando el cobro se pasó a mano, nadie lo anotó y después Mercado Pago informa el pago. Si opera un Cajero, los dos botones piden el PIN del Dueño. Mientras no se elija, ese pago no se factura.")))


# ================================================================== 0127 · cuotas con el Point
def p0127():
    c = (acobrar("Esperando el pago con tarjeta", "$34.308,40", RECARGO, True)
         + f'<div style="display: flex; align-items: center; gap: 12px; background: #fff; border: 2px solid {NAVY}; border-radius: 8px; padding: 8px 16px"><span style="color: {NAVY}; display: flex">{icon("card", 26)}</span><span style="font-size: 13.5px; font-weight: 700">En la terminal</span>{NUEVO}{SP}<span style="font-size: 26px; font-weight: 900; letter-spacing: -0.02em; line-height: 1.1">Tiene que ser en 3 cuotas</span></div>'
         + espera_box("card", "Pasá la tarjeta por el Point", "Point del mostrador. Seguí las instrucciones de la terminal.", "Vence en 2:15")
         + anot("Con 1 cuota dice «Tiene que ser en 1 cuota». Hoy la cantidad va en letra chica, al lado del nombre de la terminal. Si Mercado Pago rechaza el pedido de cuotas, no se cobra y el ticket vuelve a la caja sin recargo."))
    emitir("0127-1-Espera-Point-con-las-cuotas", "0127 · Espera del Point con las cuotas en grande",
           simple(W, c, None, sub="Tarjeta con el Point", estado=("espera", "Esperando $34.308,40"), imprimir=False, volver=None, pie_izq=btn(CANCELAR, "danger", None, 40)))

    centro = (f'<div style="height: 100%; display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 10px; text-align: center; padding: 0 24px">'
              f'<span style="display: flex; align-items: center; gap: 6px; color: {GREEN}; font-weight: 700">{icon("check", 18)}Venta 1.286 cobrada</span>'
              f'<div style="font-size: 15px; font-weight: 700">Entró el pago con tarjeta</div><div style="font-size: 56px; font-weight: 900; letter-spacing: -0.03em; line-height: 1">$34.308,40</div>'
              f'<div style="font-size: 13.5px; color: {INK2}">Point del mostrador · 10:44 · no hay vuelto</div>'
              f'<div style="display: flex; gap: 8px; margin-top: 6px">{btn("Reimprimir el ticket", "sec", "printer")}{btn("Ver la venta", "sec")}</div>'
              f'<div style="font-size: 13px; color: {INK2}; margin-top: 6px">Escaneá un producto para empezar la próxima venta.</div></div>')
    a = av("at", "Ticket 1.286: se eligieron 3 cuotas y se pagó en 1.", "Se cobró un recargo de $3.675,90.", cerrar=True)
    emitir("0127-2-Caja-aviso-de-cuotas-distintas", "0127 · Aviso de cuotas distintas a las elegidas",
           caja_body(W, estado="vacio", centro=centro, total="$0", aviso_html=con_nota(a, "Queda hasta cerrarlo con la X y no frena la venta siguiente. Al revés dice «Ticket 1.286: se eligió 1 cuota y se pagó en 6. Revisá el costo en Mercado Pago.» La venta se confirma igual y queda en la auditoría.")))


# ================================================================== 0135 · aviso de retiro
def p0135():
    a = av("info", "Conviene hacer un retiro.", "", ["Hacer un retiro"], cerrar=True, ic="drawer")
    emitir("0135-1-Caja-aviso-de-retiro", "0135 · Aviso «Conviene hacer un retiro.»",
           caja_body(W, dueno=True, cliente="Marta Giménez · debe $18.400", aviso_html=con_nota(a, "Solo lo ve el Dueño cuando entró con su PIN; nunca dice cuánto hay. No suena ni frena el escaneo. «Hacer un retiro» abre la ventana de siempre. Con la X se va y vuelve en una hora si sigue igual. Es el último en prioridad: con otro aviso antes, queda en «Ver 1 aviso más». Con el cobro abierto no aparece.")))


# ================================================================== 0130 · ofertas por kilo
TOMATE = ("0,640 kg", "Tomate redondo", "$1.900 el kilo", "$1.216", "Verdulería")


def con_oferta(html):
    """El rápido y el renglón del tomate, con la oferta por kilo a la vista."""
    html = html.replace('line-height: 1.2">Tomate redondo</span>', f'line-height: 1.2; white-space: nowrap">Tomate redondo</span><span style="display: flex; align-items: baseline; gap: 5px; font-size: 12px; line-height: 14px; white-space: nowrap"><b style="color: {NAVY}">Oferta</b><s style="color: {INK2}">$2.400/kg</s></span>')
    html = html.replace("$2.400/kg</b>", "$1.900/kg</b>")
    return html.replace('text-overflow: ellipsis">Tomate redondo</span>', f'text-overflow: ellipsis; display: flex; align-items: center; gap: 8px">Tomate redondo{TAG}</span>')


def p0130():
    titulo = "Tomate redondo a $1.900 el kilo"
    izq = panel(fila(field("Título", titulo, fid="ot")) + f'<div><div style="font-size: 12px; font-weight: 600; color: {INK2}; margin-bottom: 3px">Tipo de oferta</div>{seg(["Precio", "Por cantidad", "Combo", "Venta cruzada"], 0, True)}</div>'
                + sec("Productos") + fila(buscar("Escaneá o buscá un producto para sumarlo"), al="center")
                + tabla([("Producto", None, "l"), ("Precio normal", 124, "r"), ("Costo", 124, "r"), ("", 70, "r")], [["Tomate redondo · se vende por peso", "$2.400 el kilo", "$1.300 el kilo", btn("Sacar", "sec", None, 28)]], None, 40, "Productos de la oferta")
                + sec("Precio de la oferta", NUEVO)
                + fila(field("Precio por kilo", "1.900", suffix="$", fid="op"), f'<span style="flex: none; height: 34px; display: flex; align-items: center; font-size: 13.5px; color: {INK2}; white-space: nowrap">Normal: <b style="color: {INK}; margin-left: 4px">$2.400 el kilo</b></span>',
                       f'<span title="Cambiar uno cambia el otro" style="height: 34px; display: flex; align-items: center; color: {INK2}">{icon("transfer", 16)}</span>', field("Margen que queda", "31,6", suffix="%", fid="om"), field("Margen mínimo", "15", suffix="%", fid="oi"))
                + nota("El precio y el margen se calculan entre sí, con el costo real del kilo (compra del 22/12).")
                + sec("Cuándo") + fila(field("Desde", "26/12/2026", fid="od"), field("Hasta", "02/01/2027", fid="oh"), sel("Días", "Todos los días"))
                + aviso("info", "Si usás la balanza que imprime etiquetas,", "mandale los precios al empezar y al terminar. Las etiquetas ya impresas se cobran por lo que dicen.")
                + SP + f'<div style="display: flex; align-items: center; gap: 10px; border-top: 1px solid {LINE}; padding-top: 8px"><span style="flex: 1; font-size: 12.5px; color: {INK2}">Terminarla la saca de la caja hoy. No se borra.</span>{btn("Terminar la oferta", "danger", None, 32)}</div>',
                flex="1.25", title=titulo, right=estado("Vigente") + btn("Guardar", "pri", "check", 32, productos.APAG))
    der = (panel(productos.bigw("$600 por kilo", "Ganás con la oferta") + kv([("Ganás sin la oferta", "$1.100 por kilo"), ("Para ganar lo mismo tenés que vender", "1,8 veces más"), ("Venías vendiendo", "12,5 kg por día")])
                 + aviso("at", "Hoy no conviene: vendés 18,7 kg por día y necesitás 22,9.", ""), title="¿Conviene?", flex="none")
           + panel(kv([("Vendidos en 7 días", "131 kg · 18,7 por día"), ("Antes de la oferta", "12,5 kg por día"), ("Ganaste con la oferta", "$78.600"), ("Habrías ganado sin ella", "$96.250", AMB)])
                   + anot("Los productos por peso van solo en ofertas de precio: en «Por cantidad» y «Combo» sigue el aviso de hoy. En la lista de ofertas: «$1.900 el kilo» y lo vendido en kilos.")
                   + fila(btn("Hacer el cartel", "sec", "printer"), btn("Publicar en WhatsApp", "sec")), title="Cómo le fue"))
    emitir("0130-1-Oferta-por-kilo", "0130 · Ficha de una oferta por kilo",
           G13("Ofertas", tabs(productos.TO, 0, btn("Volver a la lista", "sec", None, 34)), izq + f'<div style="flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 12px">{der}</div>'))

    cartel = (f'<div aria-label="Vista previa del cartel" style="width: 300px; height: 212px; background: #fff; border: 1px solid #000; color: #000; display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 2px; text-align: center">'
              f'<b style="font-size: 20px; letter-spacing: .08em">OFERTA</b><b style="font-size: 19px">Tomate redondo</b><b style="font-size: 62px; font-weight: 900; letter-spacing: -0.03em; line-height: 1">$1.900</b><b style="font-size: 19px; line-height: 1.1">el kilo</b><span style="font-size: 12px; margin-top: 2px">Antes $2.400 el kilo · hasta el 02/01</span></div>')
    rows = [[cb(o), n, e, f'<span style="display: inline-flex; align-items: center; gap: 4px">{ibtn("Menos copias", "minus")}<b style="width: 18px; text-align: center">{c}</b>{ibtn("Más copias", "plus")}</span>'] for n, e, c, o in ((titulo, estado("Pendiente: oferta nueva", "at"), 2, True), ("Coca-Cola 2,25 L a $3.500", estado("Ya impreso el 15/12"), 1, False), ("Fernet + Coca", estado("Ya impreso el 20/12"), 1, False), ("2 × Yerba Playadito 1 kg", estado("Ya impreso el 01/12"), 1, False))]
    izq = panel(tabla([("", 22, "l"), ("Oferta vigente", None, "l"), ("Cartel", 200, "l"), ("Copias", 90, "l")], rows, 0, 42, "Carteles")
                + anot("No hay modelos nuevos: es el cartel de siempre con «el kilo» debajo del precio. En fiambrería suma «$190 los 100 g» en el renglón de abajo. El texto de WhatsApp dice lo mismo."), flex="1.4", title="Carteles de oferta", right=btn("Lista de todas las ofertas", "sec", "printer", 32))
    der = panel(f'<div><div style="font-size: 12px; font-weight: 600; color: {INK2}; margin-bottom: 3px">Dónde va</div>{seg(["Góndola", "Mostrador", "Estante", "Vidriera A4"], 1, True)}</div>' + fila(sel("Modelo", "Clásico blanco y negro"), sel("En la hoja A4", "De a 2 por hoja"))
                + f'<div style="flex: none; background: {BG}; border: 1px solid {LINE}; border-radius: 6px; padding: 16px; display: flex; justify-content: center; position: relative">{cartel}<span style="position: absolute; top: 8px; right: 8px">{NUEVO}</span></div>'
                + SP + fila(btn("Guardar como PDF", "sec", None, 40), btn("Imprimir 2 carteles", "pri", "printer", 40, "flex: 1; justify-content: center")), w=440, title="Cómo sale")
    emitir("0130-2-Cartel-por-kilo", "0130 · Cartel de una oferta por kilo", G13("Etiquetas", tabs(["Etiquetas · 6", "Carteles · 1", "Mis modelos"], 1), izq + der))

    items = TICKET[:4] + TICKET[5:] + [TOMATE]
    emitir("0130-3-Caja-producto-en-oferta-por-kilo", "0130 · La caja con un producto en oferta por kilo",
           con_oferta(caja_body(W, items=items, total="$30.312,50", aviso_html=anot("La palabra «Oferta» va en el renglón del ticket y en el botón del producto, con el precio normal tachado. En la búsqueda, igual. En la consulta de precio: «$1.900 el kilo hasta el 02/01».").replace("<p ", '<p role="note" '))))

    m = modal("Tomate redondo", seg(["Por peso", "Por importe"])
              + f'<div style="display: flex; gap: 12px; align-items: flex-end">{field("Gramos", "640", suffix="g", fid="g")}<div style="flex: 1">{big("$1.216", "Importe")}</div></div>'
              + quick_row(["100 g", "250 g", "500 g", "1 kg"])
              + nota("Los gramos y el importe se calculan con el precio de oferta.")
              + anot("Por importe se cobra lo pedido y suben los gramos: «$1.900 de tomate» son 1 kg. Una etiqueta de balanza con importe se cobra por lo que dice, sin otro descuento."),
              SP + btn("Volver", "sec") + btn("Agregar al ticket", "pri", "check"), 480, f"$1.900 el kilo · Oferta, antes $2.400 {NUEVO}")
    emitir("0130-4-Recuadro-de-peso-con-oferta", "0130 · Recuadro de peso con oferta por kilo",
           con_oferta(con_modal(W, m, items=TICKET[:4] + TICKET[5:], total="$29.096,50")).replace(ARTICULOS, "10 artículos · 0,285 kg"))


for f in (p0128, p0138, p0129, p0131, p0127, p0135, p0130):
    f()
print("\n".join(LAMINAS))
