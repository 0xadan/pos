"""Oferta por escalera (RF-14, RN-31, T-NUE-158): los estados que no tenían lámina, a 1920 y en papel de 80 mm.

Base: P-Oferta-escalera-1920 y P-Oferta-escalera-bajo-margen-1920 (gen.py), P-Oferta-apagada* (gen_apagada.py),
P-Oferta-con-ventas-1920 y P-WhatsApp-1920 (src/productos.py), C-Venta-busqueda, C-Consultor y C-Descuento (src/caja.py)
y P-Cartel-categoria-80mm (gen.py).

Uso: python3 -B gen_escalera.py   (escribe solo sus láminas en project/; no toca las de gen.py ni las de gen_apagada.py)
Ver: make lienzo LIENZO=<esta carpeta> SALIDA=<carpeta temporal> PANTALLAS="…".

No hay piezas nuevas. En el selector van los cinco tipos de T-NUE-158 y no va la pestaña «Sorteos»: llegan con su tarea.
Los importes se calculan acá, en centavos.
"""
import os, sys
AQUI = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, AQUI)
from gen import *  # noqa: E402,F401  piezas del lienzo y de la propuesta
from gen_apagada import motivo, TITULO_AP, VUELVE  # noqa: E402
from caja import con_modal, kbd  # noqa: E402

TIPOS5 = ["Precio", "Por cantidad", "Escalera", "Combo", "Venta cruzada"]
TO2 = ["Ofertas", "Ideas: se llevan juntos"]
NOMBRE = "Leche La Serenísima 1 L"
TITULO = f"{NOMBRE}: llevá más, pagá menos"
GRUPO = f"{NOMBRE} · grupo de 2"
PISTA = "Llevando 1 paga el precio normal · todas las unidades llevan el precio del escalón"
DOS = [("2", 175000), ("3", 165000)]
TRES = DOS + [("6", 149000)]
SOBRE = DOS + [("6", 155000)]
PIN_MARGEN = "No llega a tu margen mínimo: se activa con el PIN del Dueño y queda registrado."
PIN_COSTO = "Sigue por debajo del costo: se activa con el PIN del Dueño y queda registrado."


def lam(titulo, content, modal_html=None):
    return G(titulo, "Ofertas", "Ofertas", tabs(TO2, 0, btn("Volver a la lista", "sec", None, 34)), content, modal_html)


def tipo5():
    return f'<div><div style="font-size: 12px; font-weight: 600; color: {INK2}; margin-bottom: 3px">Tipo de oferta</div>{seg(TIPOS5, 2, True)}</div>'


def veces(base, g):
    if g <= 0:
        return "—"
    d = (base * 100 // g + 5) // 10
    return f"{d // 10},{d % 10} veces más"


# ------------------------------------------------------------------ la tabla de escalones
def celda(v, suf="", w=96, mal=False):
    m = mini(v, suf, w)
    return m.replace(f"border: 1px solid {BORDE}", f"border: 2px solid {RED}") if mal else m


def escalones(esc, costo, ro=False, sin_sacar=False):
    """esc: [(cantidad, precio en centavos o None, (campo, mensaje) o nada)]. campo: "q" o "p". Un error va bajo su celda y saca «Ganás» y «Bien»."""
    seguro = minimo_seguro(costo)
    cols = [("Llevando", 100, "l"), ("Precio por unidad", 116, "l"), ("Ganás por unidad", 122, "r"), ("", None, "l"), ("", 70, "r")]

    def cell(c, v, head=False):
        t, wd, al = c
        ws = f"width: {wd}px; flex: none" if wd else "flex: 1; min-width: 0"
        return f'<span role="{"columnheader" if head else "cell"}" style="{ws}; text-align: {"right" if al == "r" else "left"}; {NW}">{v}</span>'
    out = f'<div role="row" style="display: flex; gap: 10px; height: 26px; align-items: center; padding: 0 12px; background: {NAVY}; color: #fff; font-size: 11.5px; font-weight: 700">' + "".join(cell(c, c[0], True) for c in cols) + '</div>'
    if not esc:
        out += f'<div role="row" style="display: flex; height: 38px; align-items: center; padding: 0 12px; color: {INK2}">Sin escalones.</div>'
    for i, e in enumerate(esc):
        q, p = e[0], e[1]
        fallo = e[2] if len(e) > 2 else None
        ult = i == len(esc) - 1
        mal = fallo is None and p is not None and p < seguro
        if fallo or p is None:
            g, st = f'<span style="color: {INK2}">—</span>', ""
        else:
            g = f'<b style="{"color: " + RED if mal else ""}">{gana(p, costo)}</b>'
            st = estado("No llega a tu margen" + ("" if ro or sin_sacar else f": desde {pesos(seguro)}"), "err") if mal else estado("Bien", "ok")
        sacar = "" if sin_sacar else btn("Sacar", "sec", None, 28, APAG if ro else "")
        fila_ = [f'<span style="display: inline-flex; align-items: center; gap: 6px">{celda(q, "", 52, bool(fallo) and fallo[0] == "q")}{"o más" if ult else ""}</span>',
                 celda("" if p is None else pesos(p)[1:], "$", 104, bool(fallo) and fallo[0] == "p"), g, st, sacar]
        marca = f"background: {ROJO_F}; box-shadow: inset 4px 0 0 {RED}" if mal else ""
        abajo = f'<div style="padding: 0 12px 8px {122 if fallo[0] == "p" else 12}px">{err(fallo[1])}</div>' if fallo else ""
        out += (f'<div style="{ROW}; {marca}"><div role="row" style="display: flex; gap: 10px; height: 38px; align-items: center; padding: 0 12px">'
                + "".join(cell(c, v) for c, v in zip(cols, fila_)) + f'</div>{abajo}</div>')
    return f'<div role="table" aria-label="Escalones" style="flex: none; border: 1px solid {LINE}; border-radius: 6px; overflow: hidden; font-size: 13.5px">{out}</div>'


def pin_esc(texto, fallo=None):
    """El pedido de PIN aprobado. fallo: lo que contestó el intento; el campo queda vacío y con el foco."""
    p = pin_row(texto)
    if not fallo:
        return p
    p = p.replace("••<span", "<span", 1).replace("display: flex; align-items: center; gap: 10px; padding: 8px 10px", "display: flex; flex-wrap: wrap; align-items: center; gap: 4px 10px; padding: 8px 10px", 1)
    cola = "</span></div>"
    assert p.endswith(cola)
    return p[:-len("</div>")] + f'<span role="alert" style="width: 100%; display: flex; justify-content: flex-end">{err(fallo)}</span></div>'


# ------------------------------------------------------------------ la ficha
def izquierda(modo, esc, costo=LECHE_C, producto=GRUPO, normal=LECHE_P, arriba="", pin="", err_prod=None, err_esc=None, sucio=False, titulo=TITULO, costo_txt=None):
    """modo: nueva | vigente | ventas | apagada | apagada_ventas | terminada."""
    ro = modo in ("ventas", "apagada_ventas")
    term = modo == "terminada"
    quieta = ro or term
    caja_ro = f"background: {BG}; border: 1px solid {LINE}; border-radius: 6px; padding: 8px 10px; " if ro else ""
    cand = f'<div style="display: flex; align-items: center; gap: 6px; font-size: 12.5px; font-weight: 700; color: {INK2}">{icon("lock", 14)}Solo lectura: ya tuvo ventas</div>' if ro else ""
    prod = [[producto, pesos(normal) if normal else "—", costo_txt or pesos(costo), "" if term else btn("Sacar", "sec", None, 28, APAG if ro else "")]] if producto else []
    t_prod = tabla([("Producto", None, "l"), ("Precio normal", 110, "r"), ("Costo", 90, "r"), ("", 70, "r")], prod, None, 38, "Productos de la oferta") if prod else ""
    n = len(esc)
    mas = "" if term else f'<span style="height: 34px; display: flex; align-items: center; gap: 8px">{agregar("Agregar un escalón", ro or n == 3)}{gris(f"{n} de 3")}</span>'
    bloque = (f'<div style="{caja_ro}display: flex; flex-direction: column; gap: 10px">{cand}{tipo5()}'
              + sec("Productos") + ("" if quieta else fila(buscar("Escaneá o buscá un producto para sumarlo"), al="center")) + t_prod + (err(err_prod) if err_prod else "")
              + sec("Precio de la oferta", gris(PISTA)) + escalones(esc, costo, ro, term) + (err(err_esc) if err_esc else "")
              + fila(field("Margen mínimo", "10", suffix="%", w=236, fid="em"), mas) + '</div>')
    cab = {"nueva": estado("Borrador", "info") + SUCIO + btn("Guardar borrador", "sec", None, 32) + btn("Guardar y activar", "pri", "check", 32),
           "vigente": estado("Vigente") + (SUCIO if sucio else "") + btn("Guardar", "pri", "check", 32, "" if sucio else APAG),
           "ventas": estado("Vigente") + btn("Guardar", "pri", "check", 32, APAG),
           "apagada": estado("Apagada sola: bajo el costo", "err") + btn("Guardar", "pri", "check", 32),
           "apagada_ventas": estado("Apagada sola: bajo el costo", "err") + btn("Guardar", "pri", "check", 32),
           "terminada": estado("Terminada", "off")}[modo]
    return panel(arriba + fila(field("Título", titulo, fid="et")) + bloque + pin
                 + sec("Cuándo") + fila(field("Desde", "15/12/2026", fid="ed"), field("Hasta", "05/01/2027", fid="eh"), sel("Días", "Todos los días"))
                 + ("" if modo in ("nueva", "terminada") else pie_terminar()), flex="1.25", title="Oferta nueva" if modo == "nueva" else TITULO, right=cab)


def conviene(esc, costo=LECHE_C, cierre="", normal=LECHE_P):
    """El panel aprobado: lo que deja el escalón más barato, la tabla y el cierre (un aviso, una frase o nada)."""
    base = normal - costo

    def plata(g):
        return f'<b style="{"color: " + RED if g < 0 else ""}">{pesos(g)}</b>'
    filas = [["1", plata(base), "—"]] + [[q + (" o más" if i == len(esc) - 1 else ""), plata(p - costo), veces(base, p - costo)] for i, (q, p) in enumerate(esc)]
    return panel(bigw(f"{pesos(esc[-1][1] - costo)} por unidad", "Ganás en el escalón más barato")
                 + tabla([("Llevando", None, "l"), ("Ganás por unidad", 130, "r"), ("Para ganar lo mismo vendé", 190, "r")], filas, None, 32, "Escalón por escalón")
                 + kv([("Venías vendiendo", "14,2 u. por día")]) + cierre, title="¿Conviene?", flex="none")


def conviene_vacio(frase):
    return panel(f'<p style="margin: 0; font-size: 13.5px; color: {INK2}">{frase}</p>', title="¿Conviene?", flex="none")


def fue(inner):
    return panel(inner, title="Cómo le fue")


SIN_VENTAS = nota("Todavía no tuvo ventas.")
NO_CONVIENE_6 = aviso("err", "El escalón de 6 no conviene.", "Tendrías que vender 4,3 veces más.")


def ventas(tickets, unidades, por_dia, gano, sin, peor=False):
    return kv([("Tickets que llevaron 1 · 2 · 3 o más", tickets), ("Vendidas en 7 días", f"{unidades} u. · {por_dia} por día"), ("Antes de la oferta", "14,2 por día"),
               ("Ganaste con la oferta", gano), ("Habrías ganado sin ella", sin) + ((AMB,) if peor else ())])


BUENAS = ventas("38 · 24 · 13", "130", "18,6", "$47.500", "$46.718")
assert 30 * 47000 + 40 * 37000 + 36 * 27000 == 3862000
MALAS = ventas("30 · 20 · 12", "106", "15,1", "$38.620", "$46.718", True)


# ------------------------------------------------------------------ 1 · escalones: vacío, uno y errores
def sin_escalones(_):
    return lam("Escalera · sin escalones", izquierda("nueva", [], err_esc="Agregá al menos un escalón.")
               + derecha(conviene_vacio("Para ver cuánto ganás, completá un escalón."),
                         fue(SIN_VENTAS + anot("Así arranca al elegir «Escalera» y así queda al sacar el último escalón. El renglón rojo «Agregá al menos un escalón.» sale recién al guardar, "
                                               "y se va al agregar uno. «Agregar un escalón» suma un renglón con la cantidad que sigue y el precio vacío, con el foco en el precio. "
                                               "Sin escalones no hay nada que calcular: «¿Conviene?» usa la frase de siempre."))))


def un_escalon(_):
    uno = DOS[:1]
    return lam("Escalera · un solo escalón", izquierda("nueva", uno)
               + derecha(conviene(uno), fue(SIN_VENTAS + anot("Con un solo escalón ya es una escalera válida: «2 o más». «o más» va siempre en el último renglón, también si es el único. "
                                                              "Todo sobre el margen y sin ventas: «¿Conviene?» no da veredicto; la tabla ya dice cuánto más hay que vender."))))


def errores_cantidad(_):
    esc = [("1", 175000, ("q", "Cada escalón va desde 2 unidades.")), ("3", 165000), ("3", 155000, ("q", "Cada escalón tiene que pedir más unidades que el anterior."))]
    return lam("Escalera · errores en la cantidad", izquierda("nueva", esc)
               + derecha(conviene_vacio("Para ver cuánto ganás, corregí los escalones."),
                         fue(SIN_VENTAS + anot("El error va debajo de su celda, con el borde rojo en el campo, y sale al guardar o al salir del campo. Se va al corregirlo. "
                                               "Un renglón con error no muestra «Ganás» ni «Bien», y no se pinta de rojo: el fondo rojo es solo de «No llega a tu margen». "
                                               "Un error por renglón: primero el de la cantidad. Al guardar con errores no se manda nada y el foco va al primer campo marcado."))))


def errores_precio(_):
    esc = [("2", 185000, ("p", f"El precio de cada escalón tiene que ser menor al normal ({pesos(LECHE_P)}).")), ("3", 165000), ("6", 170000, ("p", "Cada escalón tiene que ser más barato que el anterior."))]
    return lam("Escalera · errores en el precio", izquierda("nueva", esc)
               + derecha(conviene_vacio("Para ver cuánto ganás, corregí los escalones."),
                         fue(SIN_VENTAS + anot("Igual que en la cantidad, debajo del precio. En un grupo, «el normal» es el precio más bajo de sus productos. "
                                               "Un precio vacío o en $0 usa el error de siempre del campo de importe."))))


def no_admitido(_):
    m = "Los productos por peso no van en una escalera."
    return lam("Escalera · producto que no se admite", izquierda("nueva", [], producto="Queso cremoso · se vende por peso", normal=980000, costo=720000, err_prod=m, titulo="Queso cremoso: llevá más, pagá menos")
               + derecha(conviene_vacio(m),
                         fue(SIN_VENTAS + anot("Es el renglón rojo de siempre debajo de los productos, con la frase que contesta el servidor; sale al sumar el producto, al cambiar el tipo a «Escalera» con uno ya cargado y al guardar. "
                                               "Las otras dos frases: «Un producto de precio libre no puede ir en una oferta.» · «Una escalera lleva un solo producto o un grupo.» "
                                               "Un pack no da error acá: la escalera es del producto, y en la caja las unidades cargadas como pack no cuentan para el escalón."))))


# ------------------------------------------------------------------ 2 · PIN, forzada, con ventas, apagada y terminada
def pin_lam(titulo, fallo, texto):
    return lam(titulo, izquierda("nueva", TRES, pin=pin_esc(PIN_MARGEN, fallo)) + derecha(conviene(TRES, cierre=NO_CONVIENE_6), fue(SIN_VENTAS + anot(texto))))


def pin_incorrecto(_):
    return pin_lam("Escalera · PIN incorrecto", "PIN incorrecto.", "El error va dentro del pedido de PIN, debajo del campo, con el ícono y la frase que contesta el servidor. El campo queda vacío y con el foco, y el error se va al escribir. No se guardó nada.")


def pin_bloqueado(_):
    return pin_lam("Escalera · PIN bloqueado", "Demasiados intentos. Probá de nuevo en 5 min.", "La frase es la que contesta el servidor, con los minutos que faltan. «Guardar borrador» sigue andando: el borrador no pide PIN.")


def forzada(_):
    return lam("Escalera · activada con PIN, vigente", izquierda("vigente", TRES)
               + derecha(conviene(TRES, cierre=NO_CONVIENE_6),
                         fue(SIN_VENTAS + CARTEL + anot("Ya se activó con el PIN: está vigente y en la lista dice «Bajo tu margen». El escalón sigue marcado en rojo, sin pedido de PIN. "
                                                        "Si se cambia algo y sigue sin llegar al margen, «Guardar» vuelve a pedir el PIN."))))


def con_ventas(_):
    return lam("Escalera · con ventas", izquierda("ventas", DOS, arriba=aviso("info", "Esta oferta ya tuvo ventas.", "Solo se puede cambiar el título y la fecha de fin."))
               + derecha(conviene(DOS, cierre=aviso("ok", "Conviene.", "Vendés 18,6 por día.")),
                         fue(BUENAS + CARTEL + anot("Con ventas no se tocan el tipo, el producto, los escalones ni el margen mínimo: «Sacar» y «Agregar un escalón» quedan apagados y no está el buscador. "
                                                    "Si se intenta igual, el servidor contesta lo de siempre para una oferta con ventas."))))


def apagada(_):
    c = 152000
    esc = [("2", 149000)]
    return lam("Escalera · apagada sola, sin ventas", izquierda("apagada", esc, costo=c, producto=NOMBRE, arriba=aviso("err", TITULO_AP, f"{motivo('SUBIO_COSTO', c)}. {VUELVE}"), pin=pin_esc(PIN_MARGEN))
               + derecha(conviene(esc, c, aviso("err", "El escalón de 2 no conviene.", f"Con ese precio perdés {pesos(c - 149000)} por unidad.")),
                         fue(SIN_VENTAS + anot("Un solo escalón por debajo del costo apaga toda la escalera, tenga los que tenga. El aviso es el de cualquier oferta apagada; en un grupo nombra al producto que quedó abajo. "
                                               "Cada escalón se marca contra el costo de hoy, y con alguno bajo el margen pide el PIN como siempre. Corregidos los precios, se va el pedido y al guardar vuelve a la caja. "
                                               "Apagada no lleva «Hacer el cartel» ni «Publicar en WhatsApp»."))))


def apagada_ventas(_):
    c = 152000
    esc = [("2", 149000)]
    return lam("Escalera · apagada sola, con ventas", izquierda("apagada_ventas", esc, costo=c, producto=NOMBRE, arriba=aviso("err", TITULO_AP, f"{motivo('SUBIO_COSTO', c)}. {VUELVE}"), pin=pin_esc(PIN_COSTO))
               + derecha(conviene(esc, c, aviso("err", "El escalón de 2 no conviene.", f"Con ese precio perdés {pesos(c - 149000)} por unidad.")),
                         fue(ventas("30 · 38", "106", "15,1", "$38.620", "$46.718", True).replace("1 · 2 · 3 o más", "1 · 2 o más")
                             + anot("El aviso rojo va en lugar del azul de las ventas. Los escalones ya no se pueden cambiar, así que el renglón no dice desde qué precio llega: si alguno sigue bajo el costo, «Guardar» pide el PIN acá; la otra salida es «Terminar la oferta». "
                                    "Si el costo volvió a bajar, «Guardar» anda sin cambios y sin PIN, también con un escalón entre el costo y el margen."))))


def terminada(_):
    return lam("Escalera · terminada", izquierda("terminada", DOS, arriba=aviso("info", "", "Esta oferta ya terminó: se puede ver, no cambiar."))
               + derecha(conviene(DOS), fue(BUENAS + anot("Terminada o vencida: sin «Guardar», buscador, «Sacar», «Agregar un escalón» ni «Terminar la oferta», y con todos los campos apagados. "
                                                          "«¿Conviene?» deja los números y no da veredicto. No lleva cartel ni WhatsApp."))))


# ------------------------------------------------------------------ 3 · ¿Conviene?
def conviene_sin_ventas(_):
    return lam("Escalera · ¿Conviene? sin ventas", izquierda("nueva", SOBRE)
               + derecha(conviene(SOBRE), fue(SIN_VENTAS + anot("Todos los escalones sobre el margen y sin ventas: no hay aviso. «Conviene.» y «No conviene.» salen recién con ventas. "
                                                                "Si «Venías vendiendo» no tiene datos, va una raya. No se usa el aviso «Hoy no conviene: vendés… y necesitás…» de los otros tipos."))))


def no_conviene(_):
    return lam("Escalera · con ventas y no conviene", izquierda("ventas", DOS, arriba=aviso("info", "Esta oferta ya tuvo ventas.", "Solo se puede cambiar el título y la fecha de fin."))
               + derecha(conviene(DOS, cierre=aviso("at", "No conviene.", "Con la oferta ganaste menos que sin ella.")),
                         fue(MALAS + CARTEL + anot("Conviene si lo ganado con la oferta llega a lo que se habría ganado sin ella; si no, el aviso es ámbar, porque el rojo es solo de «No llega a tu margen». "
                                                   "«Habrías ganado sin ella» va en ámbar cuando es más, como en las otras ofertas."))))


def costo_estimado(_):
    return lam("Escalera · costo estimado", izquierda("nueva", DOS, producto=NOMBRE)
               + derecha(conviene(DOS, cierre=nota("Con el costo estimado.")),
                         fue(SIN_VENTAS + anot("Sin compras cargadas el costo es estimado: «¿Conviene?» lo dice una sola vez, abajo, con la frase de siempre. Con el costo real no dice nada. "
                                               "Los escalones se controlan igual contra ese costo."))))


# ------------------------------------------------------------------ 4 · la caja
LLEVA = "2 o más: $1.750 c/u"


def lleva(t):
    return f'<b style="flex: none; font-size: 12.5px; color: {NAVY}; white-space: nowrap">{t}</b>'


def con_boton(html):
    """El rápido de la leche, con el primer escalón arriba del precio (donde hoy va «2 por $3.500»). El botón crece, como en la app."""
    viejo = 'line-height: 1.2">Huevos maple</span>'
    assert viejo in html and "$6.900</b>" in html
    i = html.rindex('<button type="button" style="height: 62px;', 0, html.index(viejo))
    html = html[:i] + html[i:].replace("height: 62px;", "min-height: 62px;", 1)
    dos = "".join(f'<span style="white-space: nowrap">{t}</span>' for t in ("2 o más:", "$1.750 c/u"))
    html = html.replace(viejo, f'line-height: 1.2">Leche La Serenísima 1&nbsp;L</span><b style="display: flex; flex-wrap: wrap; gap: 0 4px; margin: 3px 0; font-size: 12px; line-height: 14px; color: {NAVY}">{dos}</b>')
    return html.replace("$6.900</b>", "$1.850</b>")


def caja_busqueda(_):
    res = (("Leche La Serenísima 1 L", "La Serenísima", "$1.850", "24 en stock", True, LLEVA), ("Leche La Serenísima descremada 1 L", "La Serenísima", "$1.850", "18 en stock", False, LLEVA),
           ("Leche Ilolay 1 L", "Ilolay", "$1.650", "12 en stock", False, ""), ("Leche chocolatada Cindor 1 L", "Cindor", "$2.400", "Sin stock", False, ""),
           ("Leche en polvo Nido 400 g", "Nido", "$5.900", "6 en stock", False, ""), ("Dulce de leche La Serenísima 400 g", "La Serenísima", "$3.100", "9 en stock", False, "2 por $5.800"))
    lst = "".join(f'<div role="option" aria-selected="{"true" if s else "false"}" style="display: flex; align-items: center; gap: 10px; height: 40px; padding: 0 14px; {ROW}; {"background: " + SEL + "; box-shadow: inset 4px 0 0 " + NAVY + "; font-weight: 700" if s else ""}">'
                  f'{chip("Almacén")}<span style="flex: 1; min-width: 0; white-space: nowrap; overflow: hidden; text-overflow: ellipsis">{n} <span style="color: {INK2}; font-weight: 400; font-size: 12.5px">· {m}</span></span>{lleva(o) if o else ""}'
                  f'<span style="width: 110px; font-size: 12.5px; font-weight: 400; color: {AMB if "Sin" in st_ else INK2}">{st_}</span><b style="width: 100px; text-align: right">{p}</b></div>' for n, m, p, st_, s, o in res)
    enc = '<span style="width: 20px; flex: none"></span><span style="flex: 1">Producto</span><span style="width: 110px; flex: none">Stock</span><span style="width: 100px; flex: none; text-align: right">Precio</span>'
    c = (f'<div role="listbox" aria-label="Resultados" style="position: absolute; inset: 0; background: #fff; display: flex; flex-direction: column">{lst}'
         f'<div style="padding: 10px 14px">' + anot("«2 o más: $1.750 c/u» va en azul y negrita, antes del stock, en el lugar de «2 por $5.800»; a la derecha sigue el precio normal. Es el primer escalón que mejora el precio de hoy: "
                                                    "no se listan los demás, que están en la consulta de precio. En el botón del producto va arriba del precio; si no entra en un renglón baja después de los dos puntos, nunca se corta, y el botón crece. Si el producto tiene una oferta de precio, va esa («Oferta» y el normal tachado) y no el escalón. "
                                                    "El renglón del ticket es el de la oferta por cantidad.") + f'</div>{SP}'
         f'<div style="display: flex; align-items: center; gap: 14px; padding: 8px 14px; border-top: 1px solid {LINE}; font-size: 12.5px; color: {INK2}"><span>{kbd("↑")} {kbd("↓")} elegir</span><span>{kbd("Enter")} agregar al ticket</span><span>{kbd("Esc")} volver al ticket</span>{SP}<span>El ticket sigue con sus 8 productos.</span></div></div>')
    return P("Búsqueda y botón con una escalera", 1536, con_boton(caja_body(1536, modo="Búsqueda", codigo="lech", centro=c, aviso_html=None, encabezado=enc)))


def caja_consultor(_):
    tramos = ["2 o más: $1.750 c/u", "3 o más: $1.650 c/u", "6 o más: $1.490 c/u hasta el 05/01"]
    oferta = "".join(f'<b style="display: block; white-space: nowrap">{t}</b>' for t in tramos)
    m = modal("Consultar precio", f'<label style="height: 40px; border: 2px solid {NAVY}; border-radius: 6px; display: flex; align-items: center; gap: 8px; padding: 0 10px">{icon("barcode", 18, NAVY)}<input aria-label="Código o nombre" value="7790742000112" style="border: 0; outline: 0; width: 100%; font-size: 15px; font-weight: 600"></label>'
              + f'<div style="display: flex; align-items: center; gap: 8px">{chip("Almacén", 20)}<b style="font-size: 17px">{NOMBRE}</b></div>'
              + big("$1.850", "Precio")
              + f'<div style="border: 1px solid {LINE}; border-radius: 6px"><div style="display: flex; height: 34px; align-items: center; padding: 0 12px; {ROW}"><span style="flex: 1">Stock</span><b>Quedan 24 u.</b></div>'
              f'<div style="display: flex; align-items: flex-start; gap: 8px; padding: 7px 12px; {ROW}"><span style="flex: 1">Oferta vigente</span><span style="text-align: right; line-height: 1.45">{oferta}</span></div>'
              f'<div style="display: flex; height: 34px; align-items: center; gap: 8px; padding: 0 12px"><span style="flex: 1">Grupo de precio</span><b>{NOMBRE}</b></div></div>'
              + anot("El precio amarillo es el normal: el de llevar una. «Oferta vigente» trae todos los escalones en una sola frase, separados por « · »: se muestra un tramo por renglón, sin cortar ninguno. "
                     "Con un solo escalón es un renglón, como hoy. En la lista de resultados va «2 o más: $1.750 c/u», igual que en la búsqueda."),
              SP + btn("Cerrar", "sec") + btn("Agregar al ticket", "pri", "plus"), 520)
    return P("Consultor de precios con una escalera", 1536, con_modal(1536, m))


def caja_descuento(_):
    m = modal("Descuento o recargo", seg(["Descuento", "Recargo"]) + f'<div style="display: flex; gap: 12px; align-items: flex-end">{field("Cuánto", "10", fid="d1")}<div style="width: 130px">{seg(["%", "$"], 0, True)}</div></div>'
              + f'<div><div style="font-size: 12px; font-weight: 600; color: {INK2}">Se aplica a</div>{radio("Todo el ticket", True, "· $30.632,50")}{radio("Solo Galletitas Criollitas 3 u.", False, "· $2.350")}</div>'
              + f'<div style="display: flex; gap: 12px; align-items: center"><div style="flex: 1">{big("$27.569,25", "Nuevo total")}</div><span style="flex: 1; font-size: 13px; color: {INK2}">Descuento de $3.063,25</span></div>'
              + aviso("at", f"{NOMBRE} ya está en oferta.", "Con este descuento queda por debajo del margen mínimo.")
              + pin_row("El descuento pide el PIN del Dueño. El recargo no.")
              + anot("El aviso sale con la vista previa, antes de aplicar, y no frena: «Aplicar el descuento» sigue prendido. Nombra el producto y nada más: sin costo, sin margen y sin importes. "
                     "Con dos: «Leche La Serenísima 1 L y Coca-Cola 2,25 L ya están en oferta.» Con más: «Leche La Serenísima 1 L y 2 más ya están en oferta.» "
                     "Vale para cualquier tipo de oferta. En un recargo no sale."),
              SP + btn("Volver", "sec") + btn("Aplicar el descuento", "pri", "check"), 460)
    return P("Descuento a mano sobre un renglón con oferta", 1536, con_modal(1536, m))


# ------------------------------------------------------------------ 6 · cartel, lista y WhatsApp
FINA = '<div style="height: 2px; background: #000"></div>'


def escalon_cartel(q, p):
    return (f'<div style="display: flex; align-items: baseline; gap: 12px; padding: 4px 0 8px; text-align: left"><span style="flex: 1; font-size: 40px; font-weight: 800; white-space: nowrap">{q} o más</span>'
            f'<span style="font-size: 84px; font-weight: 900; letter-spacing: -0.03em; line-height: 1; white-space: nowrap">{pesos(p)}</span><span style="font-size: 28px; font-weight: 800; white-space: nowrap">c/u</span></div>')


def pie_cartel(dias=""):
    if dias:
        return f'{RAYA}<div style="font-size: 32px; font-weight: 800">{dias}</div><div style="font-size: 26px; font-weight: 500">hasta el 05/01/2027</div></div>'
    return f'{RAYA}<div style="font-size: 32px; font-weight: 800">Hasta el 05/01/2027</div></div>'


def cartel_tres(_):
    c = (f'<div style="{PAPEL}"><div style="font-size: 40px; font-weight: 900; letter-spacing: .1em">OFERTA</div>{RAYA}'
         f'<div style="font-size: 52px; font-weight: 900; letter-spacing: -0.02em; line-height: 1.05; text-wrap: balance; margin-bottom: 14px">LECHE LA SERENÍSIMA 1 L</div>'
         + FINA.join(escalon_cartel(q, p) for q, p in TRES)
         + f'<div style="font-size: 32px; font-weight: 700; margin-top: 12px">Llevando 1: {pesos(LECHE_P)}</div>' + pie_cartel())
    return papel("Cartel de escalera, tres escalones · 80 mm (576 puntos)", c, 684)


def cartel_uno(_):
    c = (f'<div style="{PAPEL}"><div style="font-size: 40px; font-weight: 900; letter-spacing: .1em">OFERTA</div>{RAYA}'
         f'<div style="font-size: 52px; font-weight: 900; letter-spacing: -0.02em; line-height: 1.05; text-wrap: balance">LECHE LA SERENÍSIMA 1 L</div>'
         f'<div style="font-size: 44px; font-weight: 900; margin-top: 14px">LLEVANDO 2 O MÁS</div>'
         f'<div style="font-size: 150px; font-weight: 900; letter-spacing: -0.04em; line-height: 1">{pesos(175000)}</div>'
         f'<div style="font-size: 52px; font-weight: 900; line-height: 1">c/u</div>'
         f'<div style="font-size: 32px; font-weight: 700; margin-top: 14px">Llevando 1: {pesos(LECHE_P)}</div>' + pie_cartel("Martes y jueves"))
    return papel("Cartel de escalera, un escalón · 80 mm (576 puntos)", c, 690)


def lista_impresa(_):
    def renglon_(nombre, izq, precio):
        return (f'<div style="padding: 10px 0 12px; border-bottom: 4px solid #000; text-align: left"><div style="font-size: 36px; font-weight: 800; line-height: 1.1">{nombre}</div>'
                f'<div style="display: flex; align-items: baseline; gap: 12px"><span style="flex: 1; font-size: 27px; font-weight: 500">{izq}</span><span style="font-size: 104px; font-weight: 900; letter-spacing: -0.04em; line-height: 1">{precio}</span></div></div>')

    def paso(q, p):
        return (f'<div style="display: flex; align-items: baseline; gap: 10px"><span style="flex: 1; font-size: 30px; font-weight: 800">{q} o más</span>'
                f'<span style="font-size: 68px; font-weight: 900; letter-spacing: -0.03em; line-height: 1.05">{pesos(p)}</span><span style="font-size: 24px; font-weight: 800">c/u</span></div>')
    esc = (f'<div style="padding: 10px 0 12px; border-bottom: 4px solid #000; text-align: left"><div style="font-size: 36px; font-weight: 800; line-height: 1.1">{NOMBRE}</div>'
           f'<div style="font-size: 27px; font-weight: 500; margin-bottom: 2px">Llevando 1: {pesos(LECHE_P)}</div>' + "".join(paso(q, p) for q, p in TRES) + '</div>')
    c = (f'<div style="{PAPEL.replace("padding: 20px 20px 28px", "padding: 0 0 0")}">'
         f'<div style="background: #000; color: #fff; padding: 18px 0 16px"><div style="font-size: 104px; font-weight: 900; letter-spacing: .06em; line-height: 1">OFERTAS</div><div style="font-size: 28px; font-weight: 700; margin-top: 4px">EL MOLINO · 15/12 AL 05/01</div></div>'
         f'<div style="padding: 0 16px">' + renglon_("Coca-Cola 2,25 L", "<s>antes $3.950</s>", "$3.500") + esc + renglon_("2 × Yerba Playadito 1 kg", "<s>antes $9.300</s>", "$8.400")
         + '<div style="font-size: 24px; font-weight: 500; padding: 10px 0">Precios por kilo o litro en la góndola de cada producto.</div></div>'
         '<div style="background: #000; color: #fff; font-size: 36px; font-weight: 900; letter-spacing: .04em; padding: 12px 0">HASTA AGOTAR STOCK</div></div>')
    return papel("Lista de ofertas con una escalera · 80 mm (576 puntos)", c, 984)


def whatsapp_escalera(_):
    coca = (f'<div style="display: flex; align-items: baseline; gap: 8px; width: 100%; padding: 5px 0; border-top: 1px solid #2B4A78"><span style="flex: 1; min-width: 0; text-align: left"><b style="display: block; font-size: 13.5px; {NW}">Coca-Cola 2,25 L</b>'
            f'<span style="font-size: 12px; text-decoration: line-through; color: #D7E0EE">$3.950</span></span><b style="font-size: 26px; font-weight: 900; letter-spacing: -0.02em; color: {YEL}; white-space: nowrap">$3.500</b></div>')
    pasos = "".join(f'<span style="display: flex; align-items: baseline; gap: 6px"><span style="flex: 1; text-align: left; font-size: 12.5px; color: #D7E0EE">{q} o más</span><b style="font-size: 19px; font-weight: 900; letter-spacing: -0.02em; white-space: nowrap">{pesos(p)}</b><span style="font-size: 12px; color: #D7E0EE">c/u</span></span>' for q, p in TRES)
    leche = (f'<div style="width: 100%; padding: 5px 0; border-top: 1px solid #2B4A78; display: flex; flex-direction: column"><b style="text-align: left; font-size: 13.5px; {NW}">{NOMBRE}</b>{pasos}</div>')
    prev = (f'<div style="width: 290px; height: 290px; flex: none; box-sizing: border-box; background: {NAVY}; border-radius: 8px; color: #fff; display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 6px; text-align: center; padding: 16px 18px"><span style="background: #fff; color: {NAVY2}; font-weight: 900; font-size: 13.5px; padding: 3px 12px; border-radius: 4px">OFERTAS DE LA SEMANA</span>'
            f'{coca}{leche}<span style="font-size: 12px; color: #D7E0EE">Hasta el 31/12 · El Molino</span></div>')
    eleg = "".join(f'<div style="display: flex; align-items: center; min-height: 34px; {ROW}">{check(n, on)}</div>' for n, on in (("Coca-Cola 2,25 L a $3.500", True), (TITULO, True), ("2 × Yerba Playadito 1 kg", False), ("Fernet + Coca", False)))
    txt = (f"🛒 ¡Ofertas de la semana en El Molino!<br>• Coca-Cola 2,25 L a <b>$3.500</b><br>• {NOMBRE}: 2 o más a <b>$1.750</b> c/u, 3 o más a <b>$1.650</b> c/u, 6 o más a <b>$1.490</b> c/u"
           "<br>Hasta el 31/12 o hasta agotar stock.<br>📍 Av. San Martín 1420")
    lab = lambda t, r="": f'<div style="display: flex; align-items: center; gap: 8px; font-size: 12px; font-weight: 600; color: {INK2}; margin-bottom: 3px"><span style="flex: 1">{t}</span>{r}</div>'
    m = modal("Publicar en WhatsApp", f'<div style="display: flex; gap: 16px"><div style="flex: none; width: 230px">{lab("Ofertas de la pieza · 2 de 4")}{eleg}<div style="font-size: 12px; color: {INK2}; margin-top: 6px">Solo las vigentes. Hasta 6 por pieza.</div></div>{prev}'
              f'<div style="flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 10px"><div>{lab("Formato")}{seg(["Posteo (cuadrado)", "Estado (vertical)"], 0, True)}</div>'
              f'<div>{lab("Texto", f"<span style=&quot;font-weight: 500&quot;>IA: 3 de 30 hoy</span>")}<div style="border: 1px solid {BORDE}; border-radius: 6px; padding: 8px 10px; font-size: 13.5px; line-height: 1.5">{txt}</div></div>'
              + fila(btn("Proponer el texto con IA", "sec", None, 32), f'<span style="flex: 1; font-size: 12px; color: {INK2}; line-height: 1.35">Pide el PIN del Dueño. Cada pedido cuenta en el cupo del día.</span>', al="center") + '</div></div>'
              + anot("La escalera ocupa un renglón de la pieza con todos sus escalones, uno abajo del otro, siempre «N o más» y sin precio tachado; el amarillo sigue siendo solo el primer precio de la pieza. "
                     "Sola en la pieza, igual, con su primer escalón en amarillo. En el texto va en un solo renglón, los escalones separados por coma; con uno: «• Leche La Serenísima 1 L: 2 o más a $1.750 c/u»."),
              f'<span style="font-size: 12.5px; color: {INK2}">El sistema no manda nada solo: vos lo pegás en WhatsApp.</span>' + SP + btn("Copiar la imagen", "sec") + btn("Copiar el texto", "sec") + btn("Abrir WhatsApp Web", "pri"), 980)
    return lam("Publicar una escalera en WhatsApp", izquierda("ventas", DOS, arriba=aviso("info", "Esta oferta ya tuvo ventas.", "Solo se puede cambiar el título y la fecha de fin.")) + derecha(conviene(DOS), fue(BUENAS)), m)


LAMINAS = [("P-Oferta-escalera-sin-escalones-1920", sin_escalones), ("P-Oferta-escalera-un-escalon-1920", un_escalon),
           ("P-Oferta-escalera-errores-cantidad-1920", errores_cantidad), ("P-Oferta-escalera-errores-precio-1920", errores_precio),
           ("P-Oferta-escalera-producto-no-admitido-1920", no_admitido),
           ("P-Oferta-escalera-pin-incorrecto-1920", pin_incorrecto), ("P-Oferta-escalera-pin-bloqueado-1920", pin_bloqueado),
           ("P-Oferta-escalera-forzada-1920", forzada), ("P-Oferta-escalera-con-ventas-1920", con_ventas),
           ("P-Oferta-escalera-apagada-1920", apagada), ("P-Oferta-escalera-apagada-con-ventas-1920", apagada_ventas),
           ("P-Oferta-escalera-terminada-1920", terminada),
           ("P-Oferta-escalera-conviene-sin-ventas-1920", conviene_sin_ventas), ("P-Oferta-escalera-no-conviene-con-ventas-1920", no_conviene),
           ("P-Oferta-escalera-costo-estimado-1920", costo_estimado),
           ("C-Busqueda-escalera-1920", caja_busqueda), ("C-Consultor-escalera-1920", caja_consultor), ("C-Descuento-oferta-bajo-margen-1920", caja_descuento),
           ("P-Cartel-escalera-80mm", cartel_tres), ("P-Cartel-escalera-un-escalon-80mm", cartel_uno), ("P-Lista-ofertas-escalera-80mm", lista_impresa),
           ("P-WhatsApp-escalera-1920", whatsapp_escalera)]

if __name__ == "__main__":
    solo = set(sys.argv[1:])
    hechas = []
    for nombre, fn in LAMINAS:
        if solo and nombre not in solo:
            continue
        ruta = os.path.join(AQUI, "project", f"{nombre}.dc.html")
        html = fn(1920).replace("</title>", " · oferta por escalera, estados que faltaban · 2026-12-31</title>", 1)
        open(ruta, "w", encoding="utf-8").write(html)
        hechas.append(nombre)
    print(len(hechas), "láminas:", " ".join(hechas))
