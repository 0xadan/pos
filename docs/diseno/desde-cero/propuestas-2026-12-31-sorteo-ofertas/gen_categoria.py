"""Oferta por categoría (RF-14, RN-31, RN-18, RF-16, T-NUE-159): los estados que no tenían lámina, a 1920 y en papel.

Base: P-Oferta-categoria-1920, P-Cartel-categoria-80mm y P-Ofertas-tipos-nuevos-1920 (gen.py), I-Hoy-oferta-apagada-1920
(gen_apagada.py), las P-Oferta-escalera-*, C-Busqueda-escalera, C-Consultor-escalera, P-Lista-ofertas-escalera-80mm y
P-WhatsApp-escalera-1920 (gen_escalera.py), C-Venta-descuento-por-monto-1920 (gen.py) y la lámina 0130-3 del precio en oferta.

Uso: python3 -B gen_categoria.py [Nombre…]   (escribe solo sus láminas en project/; no toca las de los otros generadores)
Ver: make lienzo LIENZO=<esta carpeta> SALIDA=<carpeta temporal> PANTALLAS="…".

No hay piezas nuevas. En el selector van los seis tipos de T-NUE-159 (sin «Por monto») y no va la pestaña «Sorteos».
Los importes se calculan acá, en centavos. El motivo de cada producto sigue el orden de la lámina aprobada:
sin costo cargado, no llega a tu margen, no cubre la comisión.
Otra cosa es el orden de los renglones de «Quedan afuera solos»: los que salieron (el último primero), los que nunca
entraron (no cubre la comisión, no llega a tu margen, sin costo cargado) y al final los que se pueden sumar.
"""
import os, sys
AQUI = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, AQUI)
from gen import *  # noqa: E402,F401  piezas del lienzo y de la propuesta
from gen_apagada import hoy_ap, SACALO, saca  # noqa: E402
from gen_escalera import conviene_vacio, fue, SIN_VENTAS, FINA  # noqa: E402
from caja import con_modal, kbd  # noqa: E402
from informes import renglon  # noqa: E402

TIPOS6 = ["Precio", "Por cantidad", "Escalera", "Combo", "Venta cruzada", "Por categoría"]
TO2 = ["Ofertas", "Ideas: se llevan juntos"]
TIT = "Lácteos 10 % menos"
GALLE = "Galletitas 10 % menos"
PB, MIN = 1000, 500
CUOTAS_PB = 1800
M_VUELVE = ("Vuelve a cumplir", "info")
SUMAR = btn("Sumarlo", "sec", None, 28)
SUMANDO = btn("Sumarlo", "sec", None, 28, APAG)
E_CAT = "Elegí una categoría."
E_DESC = "El descuento va de 0,01 % a 99,99 %."
E_DESC_CAMPO = E_DESC.replace(" %", "&nbsp;%")     # el signo no se separa de su número al partir el renglón
E_NINGUNO = "Ningún producto de Lácteos llega a tu margen con ese descuento."
E_SUMAR = "Ese producto ya no llega a tu margen."
FRASE_VACIA = "Para ver cuánto ganás, elegí la categoría y el descuento."
CON_VENTAS = aviso("info", "Esta oferta ya tuvo ventas.", "Solo se puede cambiar el título y la fecha de fin.")
SALIERON_COSTO = "Subió el costo y 2 productos salieron solos de su oferta."
SALIERON = "2 productos salieron solos de su oferta."
SIN_PROD = "Se quedó sin productos: la caja cobra el precio normal."


def lam(titulo, content, modal_html=None):
    return G(titulo, "Ofertas", "Ofertas", tabs(TO2, 0, btn("Volver a la lista", "sec", None, 34)), content, modal_html)


def tipo6():
    return f'<div><div style="font-size: 12px; font-weight: 600; color: {INK2}; margin-bottom: 3px">Tipo de oferta</div>{seg(TIPOS6, 5, True)}</div>'


# ------------------------------------------------------------------ quién participa
def evalua(p, c, est=False, pb=PB, mn=MIN, con_comision=True):
    """El motivo por el que queda afuera, o None si participa. Un solo motivo, en el orden de la lámina aprobada."""
    if c is None or est:
        return M_COSTO
    con = p - desc(p, pb)
    if con < minimo_seguro(c, mn):
        return M_MARGEN
    if con_comision and con - comision(con) < c:
        return M_COMISION
    return None


def A(n, p, c, motivo="auto", est=False, det="", acc="", error=None):
    return {"n": n, "p": p, "c": c, "motivo": motivo, "est": est, "det": det, "acc": acc, "error": error}


def afuera(filas, pb=PB, mn=MIN, barra=None, con_comision=True):
    """«Quedan afuera solos». barra: (desde, alto) en % de la barra de desplazamiento, cuando la lista no entra."""
    cols = [("Producto y motivo", None, "l"), ("Precio", 70, "r"), (f"Con el {pb // 100} %", 80, "r"), ("Costo", 92, "r"), ("Quedaría", 134, "r"), ("", 86, "r")]

    def cell(c, v, head=False):
        t, wd, al = c
        ws = f"width: {wd}px; flex: none" if wd else "flex: 1; min-width: 0"
        return f'<span role="{"columnheader" if head else "cell"}" style="{ws}; text-align: {"right" if al == "r" else "left"}; {NW}">{v}</span>'
    der = 22 if barra else 12
    out = f'<div role="row" style="flex: none; display: flex; gap: 10px; height: 26px; align-items: center; padding: 0 {der}px 0 12px; background: {NAVY}; color: #fff; font-size: 11.5px; font-weight: 700">' + "".join(cell(c, c[0], True) for c in cols) + '</div>'
    cuerpo = ""
    if not filas:
        cuerpo = f'<div role="row" style="display: flex; height: 38px; align-items: center; padding: 0 12px; color: {INK2}">Ninguno.</div>'
    for f in filas:
        p, c = f["p"], f["c"]
        real = evalua(p, c, f["est"], pb, mn, con_comision)
        motivo = real if f["motivo"] == "auto" else f["motivo"]
        assert motivo is not None, f["n"]
        if motivo in (M_NUEVO, M_VUELVE):
            assert real is None, f["n"]
        elif f["motivo"] != "auto":
            assert real == motivo, (f["n"], real)
        con = p - desc(p, pb)
        costo = "—" if c is None else pesos(c) + (sub("estimado") if f["est"] else "") + (sub(f["det"], AMB) if f["det"] else "")
        queda = "—" if c is None or f["est"] else gana(con, c) + (sub(f"comisión: {pesos(con - comision(con) - c)}", RED) if motivo is M_COMISION else "")
        fallo = f'<div role="alert" style="padding: 0 {der}px 7px 12px">{err(f["error"])}</div>' if f["error"] else ""
        prod = f'<div style="{NW}">{f["n"]}</div><div style="margin-top: 1px">{estado(*motivo)}</div>'
        cuerpo += (f'<div style="flex: none; {ROW}"><div role="row" style="display: flex; gap: 10px; height: 46px; align-items: center; padding: 0 {der}px 0 12px">'
                   + "".join(cell(col, v) for col, v in zip(cols, [prod, pesos(p), f"<b>{pesos(con)}</b>", costo, queda, f["acc"]])) + f'</div>{fallo}</div>')
    riel = ""
    if barra:
        riel = (f'<span aria-hidden="true" style="position: absolute; top: 0; bottom: 0; right: 0; width: 12px; background: {BG}; border-left: 1px solid {LINE}"></span>'
                f'<span aria-hidden="true" style="position: absolute; top: {barra[0]}%; height: {barra[1]}%; right: 3px; width: 6px; border-radius: 3px; background: #8793A3"></span>')
    return (f'<div role="table" aria-label="Quedan afuera" style="flex: 0 1 auto; min-height: 0; display: flex; flex-direction: column; border: 1px solid {LINE}; border-radius: 6px; overflow: hidden; font-size: 13.5px">{out}'
            f'<div style="flex: 0 1 auto; min-height: 0; overflow: hidden; position: relative; display: flex; flex-direction: column">{cuerpo}{riel}</div></div>')


BASE = [A("Manteca Sancor 100 g", 170000, 145000, M_COMISION, det="subió el 20/12"),
        A("Leche La Martona 1 L", 150000, 130000, M_MARGEN),
        A("Dulce de leche Ilolay 1 kg", 520000, 450000, M_MARGEN),
        A("Yogur casero La Granja 1 L", 240000, 170000, M_COSTO, est=True),
        A("Queso fresco, el kilo", 580000, None, M_COSTO),
        A("Flan Ser 2 u.", 130000, 90000, M_NUEVO, acc=SUMAR)]


def participantes(extra=(), sin=(), pb=PB, mn=MIN, con_comision=True):
    """Los que participan, del que menos deja al que más (por porcentaje sobre el costo)."""
    todos = [x for x in LACTEOS if x[0] not in sin] + list(extra)
    assert all(evalua(p, c, False, pb, mn, con_comision) is None for _, p, c in todos)
    return sorted(((n, p, c, p - desc(p, pb)) for n, p, c in todos), key=lambda x: (x[3] - x[2]) * 10000 // x[2])


# ------------------------------------------------------------------ la ficha
def con_error(campo, mensaje):
    """El campo con el borde rojo y su error debajo (ErrorCampo)."""
    for borde in ("border: 1px solid #8793A3", f"border: 1px solid {BORDE}"):
        if borde in campo:
            campo = campo.replace(borde, f"border: 2px solid {RED}", 1)
            break
    assert campo.endswith("</label>")
    return campo[:-len("</label>")] + err(mensaje) + "</label>"


CATEGORIAS = ["Dulces y mermeladas", "Fideos y arroz", "Galletitas", "Gaseosas y aguas", "Golosinas", "Lácteos", "Limpieza", "Yerbas e infusiones"]


def lista_categorias(sobre="Lácteos"):
    """El desplegable de siempre, abierto debajo de su campo."""
    ops = "".join(f'<div role="option" aria-selected="{"true" if c == sobre else "false"}" style="flex: none; display: flex; align-items: center; height: 30px; padding: 0 10px; font-size: 13.5px; '
                  f'{"background: " + SEL + "; box-shadow: inset 4px 0 0 " + NAVY + "; font-weight: 700" if c == sobre else ""}">{c}</div>' for c in CATEGORIAS)
    return (f'<div role="listbox" aria-label="Categoría" style="position: absolute; left: 0; top: 57px; width: calc((100% - 16px) / 3); height: 218px; background: #fff; border: 1px solid {BORDE}; border-radius: 6px; padding: 4px 0; overflow: hidden; display: flex; flex-direction: column">{ops}'
            f'<span aria-hidden="true" style="position: absolute; top: 18%; height: 34%; right: 3px; width: 6px; border-radius: 3px; background: #8793A3"></span></div>')


def izquierda(modo, titulo=TIT, cat="Lácteos", d="10", m="5", lista="", cuenta=None, arriba="", medio="", e_cat=None, e_d=None, e_abajo=None, sucio=False,
              desde="01/12/2026", hasta="31/01/2027", dias="Martes y jueves", abierto=False):
    """modo: nueva | borrador | vigente | ventas | vacia | terminada. cuenta: «6 de 24»; sin ella no se ve «Quedan afuera solos»."""
    ro = modo == "ventas"
    f_cat = sel("Categoría", cat if cat else f'<span style="color: {INK2}; font-weight: 400">Elegí una categoría</span>')
    if abierto:
        f_cat = f_cat.replace(f"border: 1px solid {BORDE}", f"border: 2px solid {NAVY}", 1)
    f_d = field("Descuento", d, suffix="%", fid="cd")
    f_m = field("Margen mínimo", m, suffix="%", fid="cm")
    if e_cat:
        f_cat = con_error(f_cat, e_cat)
    if e_d:
        f_d = con_error(f_d, e_d)
    campos = fila(f_cat, f_d, f_m, al="flex-start" if (e_cat or e_d) else "flex-end")
    if abierto:
        campos = f'<div style="position: relative; z-index: 1">{campos}{lista_categorias()}</div>'
    bloque = tipo6() + campos + (err(e_abajo) if e_abajo else "")
    if ro:
        cand = f'<div style="display: flex; align-items: center; gap: 6px; font-size: 12.5px; font-weight: 700; color: {INK2}">{icon("lock", 14)}Solo lectura: ya tuvo ventas</div>'
        bloque = f'<div style="flex: none; background: {BG}; border: 1px solid {LINE}; border-radius: 6px; padding: 8px 10px; display: flex; flex-direction: column; gap: 10px">{cand}{bloque}</div>'
    guardar = btn("Guardar", "pri", "check", 32, "" if sucio else APAG)
    borrador = estado("Borrador", "info") + (SUCIO if sucio else "") + btn("Guardar borrador", "sec", None, 32) + btn("Guardar y activar", "pri", "check", 32)
    cab = {"nueva": borrador, "borrador": borrador,
           "vigente": estado("Vigente") + (SUCIO if sucio else "") + guardar, "ventas": estado("Vigente") + guardar,
           "vacia": estado("Sin productos", "at") + guardar, "terminada": estado("Terminada", "off") + btn("Repetir la oferta", "pri", "plus", 32)}[modo]
    quedan = sec("Quedan afuera solos", gris(cuenta)) + lista if cuenta else ""
    pie_ = pie_terminar() if modo in ("vigente", "ventas", "vacia") else ""
    return panel(arriba + fila(field("Título", titulo, fid="ct")) + bloque
                 + sec("Cuándo") + fila(field("Desde", desde, fid="c1"), field("Hasta", hasta, fid="c2"), sel("Días", dias))
                 + medio + quedan + pie_, flex="1.25", title="Oferta nueva" if modo == "nueva" else titulo, right=cab)


def conviene(part, total, pb=PB, medio="tarjeta en un pago", cuotas_pb=CUOTAS_PB, con_comision=True):
    """El panel aprobado, más la comisión de las cuotas en un renglón aparte (RN-31)."""
    n0, p0, c0, con0 = part[0]
    n9, p9, c9, con9 = part[-1]
    rows = [[n, pesos(p), f"<b>{pesos(con)}</b>", gana(con, c)] for n, p, c, con in part[:5]]
    datos = [("Participan", f"{len(part)} de {total} productos"), (f"El que más deja: {n9}", gana(con9, c9))]
    if con_comision:
        datos.append((f"Con la comisión más alta ({medio}, {pct(COMISION_PB, 10000)}) te quedan", f"{pesos(con0 - comision(con0) - c0)} por unidad"))
        if cuotas_pb:
            datos.append(("Comisión de las cuotas: la cubre tu recargo", f"hasta {pct(cuotas_pb, 10000)}"))
    else:
        datos.append(("Comisión más alta cargada", "Ninguna"))
    return panel(bigw(f"{pesos(con0 - c0)} por unidad", f"El que menos deja: {n0}") + kv(datos)
                 + tabla([("Los 5 que menos dejan", None, "l"), ("Precio", 76, "r"), (f"Con el {pb // 100} %", 84, "r"), ("Ganás", 116, "r")], rows, None, 30, "Los que menos dejan"), title="¿Conviene?", flex="none")


VENTAS = [("Vendidas en 6 días de oferta", "212 u."), ("Antes, en 6 martes y jueves", "120 u."), ("Ganaste con la oferta", "$68.900"), ("Habrías ganado sin ella", "$67.200")]


def le_fue(texto_nota, filas=VENTAS, cartel=True):
    return fue(kv(filas) + (CARTEL if cartel else "") + anot(texto_nota))


# ------------------------------------------------------------------ 1 · ficha: nueva, selector, borrador y errores
def nueva(_):
    return lam("Por categoría · oferta nueva", izquierda("nueva", titulo="", cat=None, d="", m="10", desde="31/12/2026", hasta="", dias="Todos los días")
               + derecha(conviene_vacio(FRASE_VACIA),
                         fue(SIN_VENTAS + anot("Así arranca al elegir «Por categoría»: en lugar de Productos y Precio van Categoría, Descuento y Margen mínimo; el resto de la ficha es el de siempre. "
                                               "Son seis tipos: «Por monto» llega con su tarea. El margen mínimo arranca con el de Configuración. "
                                               "«Quedan afuera solos» aparece al elegir la categoría. Sin teclas nuevas: todo se alcanza con Tab y con el mouse."))))


def selector(_):
    return lam("Por categoría · selector de categoría abierto", izquierda("nueva", titulo="", cat=None, d="", m="10", desde="31/12/2026", hasta="", dias="Todos los días", abierto=True)
               + derecha(conviene_vacio(FRASE_VACIA),
                         fue(SIN_VENTAS + anot("Es el desplegable de siempre: se abre con clic, Espacio o flecha abajo; las flechas recorren, una letra salta a la primera que empieza así, Enter elige y Esc cierra. "
                                               "Van todas las categorías, por orden alfabético, también las que no tienen productos. Al elegir se calcula quién participa."))))


def borrador(_):
    part = participantes(extra=[("Flan Ser 2 u.", 130000, 90000)])
    filas = [A(f["n"], f["p"], f["c"], est=f["est"]) for f in BASE[:5]]
    return lam("Por categoría · borrador", izquierda("borrador", lista=afuera(filas), cuenta="5 de 24", sucio=True)
               + derecha(conviene(part, 24),
                         fue(SIN_VENTAS + anot("En un borrador la lista se calcula cada vez que se abre: no hay fechas de salida ni «Sumarlo». Al activar entran los que cumplen en ese momento, "
                                               "y desde ahí uno nuevo o uno que vuelve a cumplir pide «Sumarlo». Sin cartel ni WhatsApp hasta activarla."))))


def errores(_):
    return lam("Por categoría · errores de campo", izquierda("nueva", cat=None, d="0", m="10", e_cat=E_CAT, e_d=E_DESC_CAMPO, sucio=True, desde="31/12/2026", hasta="31/01/2027")
               + derecha(conviene_vacio(FRASE_VACIA),
                         fue(SIN_VENTAS + anot("El error va debajo de su campo, con el borde rojo; sale al guardar o al salir del campo y se va al corregirlo. "
                                               "Con errores no se manda nada y el foco va al primer campo marcado. El descuento admite hasta dos decimales («12,5»), y su error parte el renglón sin separar el signo % del número. "
                                               "El margen mínimo usa el error de siempre."))))


def sin_productos(_):
    m = "Librería no tiene productos para esta oferta."
    return lam("Por categoría · categoría sin productos", izquierda("nueva", titulo="Librería 10 % menos", cat="Librería", m="10", e_abajo=m, sucio=True, desde="31/12/2026", hasta="31/01/2027", dias="Todos los días")
               + derecha(conviene_vacio(m),
                         fue(SIN_VENTAS + anot("La categoría no tiene productos activos con precio (los de precio libre y los genéricos no cuentan). «¿Conviene?» lo dice apenas se elige; "
                                               "el renglón rojo sale al tocar «Guardar y activar» y se va al cambiar la categoría. No se muestra «Quedan afuera solos». «Guardar borrador» anda igual."))))


def ninguno_cumple(_):
    pb, mn = 3000, 1000
    todos = [A(n, p, c) for n, p, c in LACTEOS] + [A(f["n"], f["p"], f["c"], est=f["est"]) for f in BASE]
    assert all(evalua(f["p"], f["c"], f["est"], pb, mn) is not None for f in todos) and len(todos) == 24
    return lam("Por categoría · ningún producto llega al margen", izquierda("nueva", titulo="Lácteos 30 % menos", d="30", m="10", lista=afuera(todos[:8], pb, mn, barra=(0, 30)), cuenta="24 de 24",
                                                                           e_abajo=E_NINGUNO, sucio=True, desde="31/12/2026", hasta="31/01/2027")
               + derecha(conviene_vacio(E_NINGUNO),
                         fue(SIN_VENTAS + anot("Lo contesta el servidor al tocar «Guardar y activar» o «Activar»: la oferta no se activa sin participantes y acá no hay PIN para forzarla. "
                                               "El renglón rojo se va al cambiar la categoría, el descuento o el margen. «¿Conviene?» ya lo dice antes de guardar, y la lista muestra a todos con su motivo. «Guardar borrador» anda igual."))))


# ------------------------------------------------------------------ 2 · ficha vigente: ninguno afuera, sin participantes, lista larga, con ventas, terminada, se pisa
NOTA_CUOTAS = "La comisión de las cuotas va en su renglón, aparte: no entra en la cuenta de quién participa."


def ninguno_afuera(_):
    return lam("Por categoría · ninguno afuera", izquierda("vigente", lista=afuera([]), cuenta="0 de 18")
               + derecha(conviene(participantes(), 18), le_fue("Con todos adentro queda el renglón «Ninguno.»: la sección no se esconde. " + NOTA_CUOTAS)))


GALLETITAS = [A("Galletitas Oreo 118 g", 199000, 175000, M_MARGEN, det="subió el 28/12"),
              A("Galletitas Criollitas 3 u.", 235000, 205000, M_MARGEN, det="subió el 28/12"),
              A("Galletitas Pepitos 118 g", 180000, 158000, M_MARGEN, det="subió el 28/12"),
              A("Galletitas Toddy 126 g", 210000, 184000, M_MARGEN, det="subió el 28/12"),
              A("Galletitas Surtido Bagley 400 g", 290000, None, M_COSTO)]


def sin_participantes(_):
    return lam("Por categoría · vigente y sin productos", izquierda("vacia", titulo=GALLE, cat="Galletitas", lista=afuera(GALLETITAS), cuenta="5 de 5", arriba=aviso("at", SIN_PROD, "Vuelve al sumar uno."),
                                                                   desde="15/12/2026", hasta="15/01/2027", dias="Todos los días")
               + derecha(conviene_vacio("Hoy no participa ningún producto."),
                         le_fue("Salió el último producto y la oferta no se apaga ni se termina: sigue vigente, sin aplicar, con el estado «Sin productos». "
                                "Cuando uno vuelve a cumplir aparece «Sumarlo», y al sumarlo vuelven la caja y los botones del cartel y de WhatsApp. "
                                "Si había un cartel impreso, Hoy y Ofertas piden sacarlo.",
                                [("Vendidas en 13 días", "58 u. · 4,5 por día"), ("Antes de la oferta", "3,1 por día"), ("Ganaste con la oferta", "$14.200"), ("Habrías ganado sin ella", "$13.900")], cartel=False)))


MAS = [A("Leche Las Tres Niñas 1 L", 160000, 139000, M_MARGEN, det="subió el 27/12"),
       A("Yogur Sancor bebible 900 g", 250000, 215000, M_MARGEN, det="subió el 22/12"),
       A("Crema Tregar 200 ml", 210000, 185000, M_MARGEN),
       A("Manteca Tonadita 200 g", 300000, 262000, M_MARGEN),
       A("Queso por salut, el kilo", 990000, None, M_COSTO),
       A("Postre Sublime 120 g", 110000, 80000, M_VUELVE, det="salió el 18/12", acc=SUMAR)]


def lista_larga(_):
    orden = [MAS[0], MAS[1], BASE[0], BASE[1], BASE[2], MAS[2], MAS[3], BASE[3], BASE[4], MAS[4], MAS[5], BASE[5]]
    return lam("Por categoría · lista larga", izquierda("vigente", lista=afuera(orden[:8], barra=(0, 52)), cuenta="12 de 30 · 2 para sumar")
               + derecha(conviene(participantes(), 30),
                         le_fue("La lista tiene desplazamiento propio: el encabezado queda fijo y la ficha no se mueve. Orden: los que salieron, del último al primero; "
                                "después los que nunca entraron, por motivo («No cubre la comisión», «No llega a tu margen», «Sin costo cargado»), y al final los que se pueden sumar. "
                                "Si alguno espera «Sumarlo», la cuenta lo dice («2 para sumar»).")))


def con_ventas(_):
    ventas = [("Vendidas en 6 días de oferta", "212 u. y 3,4 kg")] + VENTAS[1:]
    return lam("Por categoría · con ventas", izquierda("ventas", lista=afuera(BASE, barra=(0, 70)), cuenta="6 de 24 · 1 para sumar", arriba=CON_VENTAS)
               + derecha(conviene(participantes(), 24),
                         le_fue("Con ventas no se tocan el tipo, la categoría, el descuento ni el margen mínimo; «Sumarlo» sigue andando. Es el candado de las otras ofertas. "
                                "Si se vendieron productos por peso, unidades y kilos van separados.", ventas)))


def terminada(_):
    filas = [A(f["n"], f["p"], f["c"], f["motivo"], f["est"], f["det"]) for f in BASE]
    return lam("Por categoría · terminada", izquierda("terminada", lista=afuera(filas), cuenta="6 de 24", arriba=aviso("info", "", "Esta oferta ya terminó: se puede ver, no cambiar."), hasta="30/12/2026")
               + derecha(conviene(participantes(), 24),
                         le_fue("Terminada o vencida: sin «Guardar», «Sumarlo» ni «Terminar la oferta», y con todos los campos apagados. El único botón es «Repetir la oferta», el de los otros tipos: "
                                "abre una nueva con los mismos datos, desde hoy y por la misma cantidad de días. La lista queda como estaba el último día. No lleva cartel ni WhatsApp.",
                                [("Vendidas en 9 días de oferta", "318 u.")] + [("Antes, en 9 martes y jueves", "180 u."), ("Ganaste con la oferta", "$103.400"), ("Habrías ganado sin ella", "$100.800")], cartel=False)))


def se_pisa(_):
    pisa = aviso("at", "Se pisa con «Leche La Serenísima 1 L: llevá más, pagá menos» del 15/12 al 05/01.", "En la caja se aplica la que más le conviene al cliente.")
    return lam("Por categoría · se pisa con otra oferta", izquierda("vigente", lista=afuera(BASE, barra=(0, 86)), cuenta="6 de 24 · 1 para sumar", medio=pisa)
               + derecha(conviene(participantes(), 24),
                         le_fue("Es el aviso de siempre, debajo de las fechas: nombra cada oferta vigente que comparte un producto que participa y no frena el guardado. "
                                "Con dos: «Se pisa con «A» del… y «B» del…». Dos ofertas de la misma categoría también se pisan.")))


# ------------------------------------------------------------------ 3 · las filas: sumar, en curso, error y sin comisión
THOLEM = A("Queso untable Tholem 190 g", 205000, 180000, M_MARGEN, det="salió el 28/12")
SIN_THOLEM = ("Queso untable Tholem 190 g",)


def sumarlo(_):
    filas = [THOLEM, BASE[1], BASE[3], A("Manteca Sancor 100 g", 170000, 138000, M_VUELVE, det="salió el 20/12", acc=SUMAR), A("Flan Ser 2 u.", 130000, 90000, M_NUEVO, acc=SUMANDO)]
    return lam("Por categoría · «Sumarlo» en curso", izquierda("vigente", lista=afuera(filas), cuenta="5 de 22 · 2 para sumar")
               + derecha(conviene(participantes(sin=SIN_THOLEM), 22),
                         le_fue("«Vuelve a cumplir»: salió y hoy cumple de nuevo; no entra solo. Debajo del costo va «subió el 20/12» si salió por el costo y «salió el 28/12» si fue por otra cosa (precio, comisión o margen). "
                                "Mientras se suma, ese botón queda apagado; al terminar el renglón se va de la lista y sube «Participan».")))


def sumarlo_error(_):
    filas = [THOLEM, A("Manteca Sancor 100 g", 170000, 145000, M_COMISION, det="subió el 31/12", error=E_SUMAR), BASE[1], BASE[3],
             A("Flan Ser 2 u.", 130000, 90000, M_NUEVO, acc=SUMAR, error="Algo falló. Probá de nuevo.")]
    return lam("Por categoría · «Sumarlo» con error", izquierda("vigente", lista=afuera(filas), cuenta="5 de 22 · 1 para sumar")
               + derecha(conviene(participantes(sin=SIN_THOLEM), 22),
                         le_fue("El error va en su renglón, con la frase que contesta el servidor. Si el producto dejó de cumplir mientras tanto, el renglón pasa a su motivo y pierde el botón; "
                                "si fue otra falla, el botón se vuelve a prender con el foco. Se borra al probar de nuevo o al salir de la ficha.")))


def sin_comision(_):
    part = participantes(extra=[("Manteca Sancor 100 g", 170000, 145000)], con_comision=False)
    return lam("Por categoría · sin comisiones cargadas", izquierda("vigente", lista=afuera(BASE[1:], con_comision=False), cuenta="5 de 24 · 1 para sumar")
               + derecha(conviene(part, 24, con_comision=False),
                         le_fue("Sin ninguna comisión cargada en las cuentas activas la cuenta es solo contra el margen, y el renglón lo dice: «Ninguna». No va el renglón de las cuotas. "
                                "Con otra comisión más alta cambia el medio: «(transferencia, 1,5 %)» o «(QR, 0,8 %)».")))


# ------------------------------------------------------------------ 4 · Ofertas y Hoy
AV_CARTEL = (saca(GALLE), SIN_PROD, SACALO)
AV_SALIDAS = ("Manteca Sancor 100 g y Queso untable Tholem 190 g.", f"Ir a {TIT}")


def ofertas(_):
    filas = [("Coca-Cola 2,25 L a $3.500", "Precio", "Vigente", "ok", "15/12 al 31/12", "14,1 %", "46 u."),
             ("2 × Yerba Playadito 1 kg", "Por cantidad", "Vence en 2 días", "at", "01/12 al 24/12", "18 %", "31 u."),
             ("Leche La Serenísima 1 L: llevá más, pagá menos", "Escalera", "Vigente", "ok", "15/12 al 05/01", "19,5 %", "130 u."),
             (TIT, "Por categoría", "Salieron 2 productos", "at", "01/12 al 31/01", "10,7 %", "212 u."),
             (GALLE, "Por categoría", "Sin productos", "at", "15/12 al 15/01", "—", "58 u."),
             ("Fernet + Coca", "Combo", "Vigente", "ok", "20/12 al 05/01", "21 %", "12 u."),
             ("Llevando queso, salame más barato", "Venta cruzada", "Bajo tu margen", "err", "18/12 al 28/12", "7 %", "9 u."),
             ("Pan dulce a $6.900", "Precio", "Borrador", "info", "sin fechas", "25 %", "—"),
             ("3 × 2 en Jugo Tang", "Por cantidad", "Terminada", "off", "01/11 al 30/11", "22 %", "204 u.")]
    cards = f'<div style="flex: none; display: flex; gap: 12px">{tarjeta("5", "Vigentes")}{tarjeta("1", "Vencen pronto", "en 2 días", "at")}{tarjeta("1", "Bajo tu margen", "revisala", "err")}{tarjeta("$38.400", "Ganaste con ofertas este mes")}</div>'
    t = tabla([("Oferta", None, "l"), ("Tipo", 120, "l"), ("Estado", 200, "l"), ("Fechas", 120, "l"), ("Ganás", 70, "r"), ("Vendido", 80, "r"), ("", 170, "r")],
              [[n, tp_, estado(e, k), f, g, v, ""] for n, tp_, e, k, f, g, v in filas], None, 42, "Ofertas")
    p = panel(fila(buscar("Buscar una oferta"), filtros(["Todas", "Vigentes", "Borradores", "Terminadas"], 0), al="center", gap=12)
              + aviso("err", *AV_CARTEL) + aviso("at", SALIERON, *AV_SALIDAS) + t
              + anot("El aviso ámbar dice «Subió el costo y…» solo si todos salieron por el costo; si alguno salió por otra cosa (precio, comisión o margen), «2 productos salieron solos de su oferta.». Con uno: «1 producto salió solo de su oferta.» "
                     "Se va al abrir la ficha. El estado «Salió 1 producto» o «Salieron 2 productos» dura mientras haya salidos sin sumar. "
                     "«Sin productos»: vigente, pero hoy no participa ninguno; no cuenta en «Vigentes», no entra en «Imprimir carteles de las vigentes» y en «Ganás» lleva una raya. "
                     "El aviso rojo sale solo si tiene un cartel impreso sin sacar."), pad=12)
    return G("Por categoría · avisos y estados de la lista", "Ofertas", "Ofertas", tabs(TO2, 0, btn("Imprimir carteles de las vigentes", "sec", "printer", 34) + btn("Oferta nueva", "pri", "plus", 34)), cards + p, col=True)


def hoy(_):
    html = hoy_ap("Oferta por categoría: salieron productos y quedó sin productos", [renglon("err", *AV_CARTEL)],
                  "El renglón rojo es el de cartel de siempre; sale solo si la oferta tiene un cartel impreso sin sacar, y «Ya lo saqué» lo marca. "
                  "El ámbar, abajo, es el mismo aviso de Ofertas, con los mismos dos textos, y se va al abrir la ficha; con varias ofertas lleva a la primera y después a la que sigue. Si no entra, el título parte en dos renglones.")
    viejo = renglon("at", "El Molino va por el 92 % del tope anual.", "Conviene cobrar con otra cuenta.", "Ir a Facturación")
    assert viejo in html and html.count("Para tener en cuenta · 3") == 2
    # El título no se corta: en esta columna parte en dos renglones, con el ícono en el primero.
    nuevo = renglon("at", SALIERON_COSTO, "Manteca Sancor 100 g y Yogur Sancor bebible 900 g.", f"Ir a {TIT}")
    nuevo = nuevo.replace("display: inline-flex; align-items: center; gap: 4px", "display: inline-flex; align-items: baseline; gap: 4px", 1).replace("white-space: nowrap", "white-space: normal", 1)
    return html.replace(viejo, nuevo + viejo, 1).replace("Para tener en cuenta · 3", "Para tener en cuenta · 4")


# ------------------------------------------------------------------ 5 · la caja
def renglon_caja(c, d, det, p, r, elegido=False):
    bg = f"background: {SEL}; box-shadow: inset 4px 0 0 {NAVY}" if elegido else ""
    ctl = f'<span style="display: flex; gap: 4px">{ibtn("Quitar uno", "minus")}{ibtn("Sumar uno", "plus")}</span>' if elegido else ""
    quitar = (f'<button type="button" aria-label="Quitar del ticket" title="Quitar del ticket" style="width: 26px; height: 26px; flex: none; margin-left: 2px; border-radius: 5px; border: 1px solid #D9A19C; background: #fff; color: {RED}; display: flex; align-items: center; justify-content: center">{icon("x", 14)}</button>'
              if elegido else '<span style="width: 26px; flex: none; margin-left: 2px"></span>')
    return (f'<div role="row" style="display: flex; align-items: center; gap: 10px; height: 38px; padding: 0 14px; {ROW}; {bg}">'
            f'{chip(r)}<span style="width: 68px; flex: none; font-weight: 700; text-align: right">{c}</span>'
            f'<span style="flex: 1; min-width: 0; font-weight: {700 if elegido else 500}; white-space: nowrap; overflow: hidden; text-overflow: ellipsis">{d}</span>'
            f'{ctl}<span style="width: 118px; flex: none; color: {INK2}; font-size: 12.5px; text-align: right; white-space: nowrap">{det}</span>'
            f'<span style="width: 92px; flex: none; text-align: right; font-weight: 700">{pesos(p)}</span>{quitar}</div>')


def ajuste_caja(titulo, importe):
    """El renglón de oferta de siempre, como lo muestra la caja: etiqueta, «Oferta: <título>» y el importe en negativo, en verde; sin cantidad ni botones."""
    return (f'<div role="row" style="display: flex; align-items: center; gap: 10px; height: 38px; padding: 0 14px; {ROW}">'
            f'<span style="width: 20px; flex: none"></span><span style="width: 68px; flex: none"></span>'
            f'<span style="flex: 1; min-width: 0; display: flex; align-items: center; gap: 7px; color: {GREEN}; font-weight: 600">{icon("tag", 12)}<span style="min-width: 0; {NW}">Oferta: {titulo}</span></span>'
            f'<span style="width: 92px; flex: none; text-align: right; font-weight: 700; color: {GREEN}">{pesos(-importe)}</span><span style="width: 26px; flex: none; margin-left: 2px"></span></div>')


def caja_ticket(_):
    tk = [("2", "Coca-Cola 2,25 L", "$3.950 c/u", 790000, "Almacén", False), ("3", "Leche La Serenísima 1 L", "$1.850 c/u", 555000, "Almacén", True),
          ("1", "Manteca Sancor 100 g", "$1.700 c/u", 170000, "Almacén", False), ("1", "Pan lactal Fargo blanco", "$3.200 c/u", 320000, "Panadería", False),
          ("2", "Yogur Ser firme 190 g", "$1.100 c/u", 220000, "Almacén", True)]
    rows, total = "", 0
    for i, (c, d, det, p, r, participa) in enumerate(tk):
        rows += renglon_caja(c, d, det, p, r, i == len(tk) - 1)
        total += p
        if participa:
            rows += ajuste_caja(TIT, desc(p, PB))
            total -= desc(p, PB)
    assert total == 1977500
    nota_ = '<div style="margin: 0 12px 10px">' + anot("Cada producto que participa lleva debajo el renglón de oferta de siempre: la etiqueta, «Oferta:» con el título y el importe en negativo, en verde. No se quita a mano y se va con su producto; el nombre del producto va sin la marca «Oferta». El ticket impreso los repite igual. "
                                                        "Manteca Sancor salió de la oferta: paga el precio normal, sin aviso. Lo ya descontado se conserva si el producto sale con el ticket abierto o en espera; "
                                                        "una unidad que se sume después va en otro renglón, al precio normal. Por peso, igual; con un importe tecleado, el renglón lleva «Oferta» y el kilo rebajado. "
                                                        "Un pack y una etiqueta con importe van sin descuento. El cajero no ve motivos, costos ni márgenes.") + '</div>'
    b = caja_body(1536, centro=rows, aviso_html=None, total=pesos(total)).replace("Total · 11 artículos · 0,925 kg", "Total · 9 artículos")
    viejo = '<div style="display: flex; gap: 8px; align-items: center; padding: 0 12px 10px; ">'
    assert viejo in b
    return P("Venta · descuento por categoría en el ticket", 1536, b.replace(viejo, nota_ + viejo, 1))


def oferta_precio(normal):
    return f'<span style="flex: none; font-size: 12.5px; white-space: nowrap"><b>Oferta</b> <s style="color: {INK2}; font-weight: 400">{pesos(normal)}</s></span>'


def con_boton(html):
    """El rápido de la leche con el precio en oferta de la lámina 0130-3: «Oferta», el normal tachado y, abajo, el precio con el 10 %."""
    viejo = 'line-height: 1.2">Huevos maple</span>'
    assert viejo in html and "$6.900</b>" in html
    arriba = f'<span style="display: flex; align-items: baseline; gap: 5px; margin: 3px 0; font-size: 12px; line-height: 14px"><b>Oferta</b><s style="color: {INK2}">$1.850</s></span>'
    i = html.rindex('<button type="button" style="height: 62px;', 0, html.index(viejo))
    html = html[:i] + html[i:].replace("height: 62px;", "min-height: 62px;", 1)
    return html.replace(viejo, f'line-height: 1.2">Leche La Serenísima 1&nbsp;L</span>{arriba}').replace("$6.900</b>", "$1.665</b>")


def caja_busqueda(_):
    res = (("Leche La Serenísima 1 L", "La Serenísima", 185000, "24 en stock", True, True), ("Leche La Serenísima descremada 1 L", "La Serenísima", 185000, "18 en stock", False, True),
           ("Leche Ilolay 1 L", "Ilolay", 165000, "12 en stock", False, True), ("Leche La Martona 1 L", "La Martona", 150000, "9 en stock", False, False),
           ("Leche chocolatada Cindor 1 L", "Cindor", 270000, "Sin stock", False, True), ("Leche en polvo Nido 400 g", "Nido", 590000, "6 en stock", False, True),
           ("Dulce de leche La Serenísima 400 g", "La Serenísima", 290000, "9 en stock", False, True))
    lst = "".join(f'<div role="option" aria-selected="{"true" if s else "false"}" style="display: flex; align-items: center; gap: 10px; height: 40px; padding: 0 14px; {ROW}; {"background: " + SEL + "; box-shadow: inset 4px 0 0 " + NAVY + "; font-weight: 700" if s else ""}">'
                  f'{chip("Almacén")}<span style="flex: 1; min-width: 0; white-space: nowrap; overflow: hidden; text-overflow: ellipsis">{n} <span style="color: {INK2}; font-weight: 400; font-size: 12.5px">· {m}</span></span>{oferta_precio(p) if o else ""}'
                  f'<span style="width: 110px; font-size: 12.5px; font-weight: 400; color: {AMB if "Sin" in st_ else INK2}">{st_}</span><b style="width: 100px; text-align: right">{pesos(p - desc(p, PB)) if o else pesos(p)}</b></div>' for n, m, p, st_, s, o in res)
    enc = '<span style="width: 20px; flex: none"></span><span style="flex: 1">Producto</span><span style="width: 110px; flex: none">Stock</span><span style="width: 100px; flex: none; text-align: right">Precio</span>'
    c = (f'<div role="listbox" aria-label="Resultados" style="position: absolute; inset: 0; background: #fff; display: flex; flex-direction: column">{lst}'
         f'<div style="padding: 10px 14px">' + anot("Es el precio en oferta de siempre: «Oferta», el normal tachado y el precio con el 10 %, en la búsqueda, en el botón del producto y en el visor. "
                                                    "Sale solo en los productos que participan y en los días de la oferta: Leche La Martona quedó afuera y va a su precio, sin aviso. "
                                                    "Si el producto tiene además una oferta de precio, se muestra el precio más bajo de los dos. Por peso, el precio rebajado es el del kilo.") + f'</div>{SP}'
         f'<div style="display: flex; align-items: center; gap: 14px; padding: 8px 14px; border-top: 1px solid {LINE}; font-size: 12.5px; color: {INK2}"><span>{kbd("↑")} {kbd("↓")} elegir</span><span>{kbd("Enter")} agregar al ticket</span><span>{kbd("Esc")} volver al ticket</span>{SP}<span>El ticket sigue con sus 8 productos.</span></div></div>')
    return P("Búsqueda y botón con una oferta por categoría", 1536, con_boton(caja_body(1536, modo="Búsqueda", codigo="lech", centro=c, aviso_html=None, encabezado=enc)))


def caja_consultor(_):
    m = modal("Consultar precio", f'<label style="height: 40px; border: 2px solid {NAVY}; border-radius: 6px; display: flex; align-items: center; gap: 8px; padding: 0 10px">{icon("barcode", 18, NAVY)}<input aria-label="Código o nombre" value="7790742000112" style="border: 0; outline: 0; width: 100%; font-size: 15px; font-weight: 600"></label>'
              + f'<div style="display: flex; align-items: center; gap: 8px">{chip("Almacén", 20)}<b style="font-size: 17px">Leche La Serenísima 1 L</b></div>'
              + big("$1.665", "Oferta, antes $1.850")
              + f'<div style="border: 1px solid {LINE}; border-radius: 6px"><div style="display: flex; height: 34px; align-items: center; padding: 0 12px; {ROW}"><span style="flex: 1">Stock</span><b>Quedan 24 u.</b></div>'
              f'<div style="display: flex; height: 34px; align-items: center; gap: 8px; padding: 0 12px; {ROW}"><span style="flex: 1">Oferta vigente</span><b>10 % menos: $1.665 hasta el 31/01</b></div>'
              f'<div style="display: flex; height: 34px; align-items: center; gap: 8px; padding: 0 12px"><span style="flex: 1">Grupo de precio</span><b>Leche La Serenísima 1 L</b></div></div>'
              + anot("El amarillo es lo que paga el cliente, como en la oferta de precio: arriba «Oferta, antes $1.850» y grande el precio con el 10 %. "
                     "«Oferta vigente» dice el porcentaje, el precio que queda y hasta cuándo, en un renglón. Por peso: «Oferta, antes $9.800», «$8.820 el kilo» y «10 % menos: $8.820 el kilo hasta el 31/01». "
                     "Si el producto quedó afuera, o un día que la oferta no corre, el amarillo vuelve a «Precio» con el normal y ese renglón no sale. No nombra la categoría ni dice por qué."),
              SP + btn("Cerrar", "sec") + btn("Agregar al ticket", "pri", "plus"), 520)
    return P("Consultor de precios con una oferta por categoría", 1536, con_modal(1536, m))


# ------------------------------------------------------------------ 6 · cartel, lista y WhatsApp
def cartel_largo(_):
    c = (f'<div style="{PAPEL}">'
         f'<div style="font-size: 40px; font-weight: 900; letter-spacing: .1em">OFERTA</div>{RAYA}'
         f'<div style="font-size: 76px; font-weight: 900; letter-spacing: -0.02em; line-height: 1.05; text-wrap: balance">YERBAS E INFUSIONES</div>'
         f'<div style="font-size: 190px; font-weight: 900; letter-spacing: -0.04em; line-height: 1">10 %</div>'
         f'<div style="font-size: 76px; font-weight: 900; letter-spacing: -0.02em; line-height: 1">MENOS</div>'
         f'<div style="font-size: 32px; font-weight: 700; margin-top: 14px">en productos participantes</div>{RAYA}'
         f'<div style="font-size: 32px; font-weight: 800">Hasta el 31/01/2027</div></div>')
    return papel("Cartel de oferta por categoría, nombre largo y todos los días · 80 mm (576 puntos)", c, 686)


def cartel_a4(_):
    """La hoja A4 (210 × 297 mm a 96 puntos por pulgada) con la maqueta actual: banda negra, nombre, titular gigante y vigencia al pie."""
    raya = '<div style="flex: none; height: 3px; background: #000"></div>'
    c = (f'<div style="width: 794px; height: 1123px; background: #fff; color: #000; font-family: Inter, sans-serif; text-align: center; padding: 38px; line-height: 1.1; font-variant-numeric: tabular-nums; display: flex; flex-direction: column">'
         f'<div style="flex: none; height: 92px; background: #000; color: #fff; font-size: 64px; font-weight: 900; letter-spacing: .12em; display: flex; align-items: center; justify-content: center">OFERTA</div>'
         f'<div style="flex: none; font-size: 124px; font-weight: 900; letter-spacing: -0.02em; line-height: 1; padding: 34px 0 30px; text-wrap: balance">LÁCTEOS</div>{raya}'
         f'<div style="flex: 1; min-height: 0; display: flex; flex-direction: column; justify-content: center">'
         f'<div style="font-size: 296px; font-weight: 900; letter-spacing: -0.05em; line-height: 1; white-space: nowrap">10 %</div>'
         f'<div style="font-size: 132px; font-weight: 900; letter-spacing: -0.02em; line-height: 1">MENOS</div>'
         f'<div style="font-size: 48px; font-weight: 700; margin-top: 22px">en productos participantes</div></div>{raya}'
         f'<div style="flex: none; font-size: 48px; font-weight: 800; padding-top: 26px">Martes y jueves</div>'
         f'<div style="flex: none; font-size: 36px; font-weight: 500; padding-top: 4px">hasta el 31/01/2027</div></div>')
    return page("Cartel de oferta por categoría · A4 vertical (210 × 297 mm)", 794, c, "#fff", "#000", h=1123)


def cartel_a4_x2(_):
    """La hoja A4 de a 2: el cartel apaisado (297 × 210 mm) dos veces, achicado a media hoja, con la línea de corte al medio.
    Textos, orden y alturas de `categoriaHorizontal` (frontend/src/components/carteles/moldes/dibujoA4.ts); letra y pesos de P-Cartel-categoria-A4."""
    f = 794 / 297                                   # puntos de la lámina por cada mm del cartel apaisado, ya achicado

    def t(y, txt, s, peso, ls="0"):                 # y: línea de base en mm, como en el molde
        px = s * f
        return (f'<div style="position: absolute; left: {10 * f:.1f}px; right: {10 * f:.1f}px; top: {y * f - 0.8635 * px:.1f}px; font-size: {px:.1f}px; font-weight: {peso}; '
                f'letter-spacing: {ls}; line-height: 1; white-space: nowrap">{txt}</div>')

    medio = (f'<div style="position: relative; flex: none; width: 794px; height: 561.5px; overflow: hidden">'
             f'<div style="position: absolute; left: {10 * f:.1f}px; top: {10 * f:.1f}px; width: {277 * f:.1f}px; height: {22 * f:.1f}px; background: #000; color: #fff; font-size: {16 * f:.1f}px; font-weight: 900; letter-spacing: .12em; '
             f'display: flex; align-items: center; justify-content: center">OFERTA</div>'
             + t(62, "LÁCTEOS", 26, 900, "-0.02em") + t(132, "10 %", 70, 900, "-0.05em") + t(158, "MENOS", 26, 900, "-0.02em") + t(175, "en productos participantes", 11, 700)
             + f'<div style="position: absolute; left: {10 * f:.1f}px; top: {183 * f - 1:.1f}px; width: {277 * f:.1f}px; height: 2px; background: #000"></div>'
             + t(197, "Martes y jueves · hasta el 31/01/2027", 10, 800) + '</div>')
    corte = '<div aria-hidden="true" style="position: absolute; left: 0; right: 0; top: 561px; height: 1px; background: repeating-linear-gradient(90deg, #000 0 8px, transparent 8px 16px)"></div>'
    c = (f'<div style="position: relative; width: 794px; height: 1123px; background: #fff; color: #000; font-family: Inter, sans-serif; text-align: center; font-variant-numeric: tabular-nums; display: flex; flex-direction: column">'
         f'{medio}{medio}{corte}</div>')
    return page("Cartel de oferta por categoría · A4 de a 2 por hoja (210 × 297 mm)", 794, c, "#fff", "#000", h=1123)


def lista_impresa(_):
    def renglon_(nombre, izq, precio):
        return (f'<div style="padding: 10px 0 12px; border-bottom: 4px solid #000; text-align: left"><div style="font-size: 36px; font-weight: 800; line-height: 1.1">{nombre}</div>'
                f'<div style="display: flex; align-items: baseline; gap: 12px"><span style="flex: 1; font-size: 27px; font-weight: 500">{izq}</span><span style="font-size: 104px; font-weight: 900; letter-spacing: -0.04em; line-height: 1">{precio}</span></div></div>')
    cat = ('<div style="padding: 10px 0 12px; border-bottom: 4px solid #000; text-align: left"><div style="font-size: 36px; font-weight: 800; line-height: 1.1">Lácteos</div>'
           '<div style="font-size: 27px; font-weight: 500">en productos participantes</div>'
           '<div style="display: flex; align-items: baseline; justify-content: flex-end; gap: 14px"><span style="font-size: 104px; font-weight: 900; letter-spacing: -0.04em; line-height: 1">10 %</span>'
           '<span style="font-size: 44px; font-weight: 900">menos</span></div></div>')
    c = (f'<div style="{PAPEL.replace("padding: 20px 20px 28px", "padding: 0 0 0")}">'
         f'<div style="background: #000; color: #fff; padding: 18px 0 16px"><div style="font-size: 104px; font-weight: 900; letter-spacing: .06em; line-height: 1">OFERTAS</div><div style="font-size: 28px; font-weight: 700; margin-top: 4px">EL MOLINO · 15/12 AL 31/01</div></div>'
         f'<div style="padding: 0 16px">' + renglon_("Coca-Cola 2,25 L", "<s>antes $3.950</s>", "$3.500") + cat + renglon_("2 × Yerba Playadito 1 kg", "<s>antes $9.300</s>", "$8.400")
         + '<div style="font-size: 24px; font-weight: 500; padding: 10px 0">Precios por kilo o litro en la góndola de cada producto.</div></div>'
         '<div style="background: #000; color: #fff; font-size: 36px; font-weight: 900; letter-spacing: .04em; padding: 12px 0">HASTA AGOTAR STOCK</div></div>')
    return papel("Lista de ofertas con una oferta por categoría · 80 mm (576 puntos)", c, 902)


def whatsapp(_):
    coca = (f'<div style="display: flex; align-items: baseline; gap: 8px; width: 100%; padding: 5px 0; border-top: 1px solid #2B4A78"><span style="flex: 1; min-width: 0; text-align: left"><b style="display: block; font-size: 13.5px; {NW}">Coca-Cola 2,25 L</b>'
            f'<span style="font-size: 12px; text-decoration: line-through; color: #D7E0EE">$3.950</span></span><b style="font-size: 26px; font-weight: 900; letter-spacing: -0.02em; color: {YEL}; white-space: nowrap">$3.500</b></div>')
    lact = (f'<div style="display: flex; align-items: baseline; gap: 8px; width: 100%; padding: 5px 0; border-top: 1px solid #2B4A78"><span style="flex: 1; min-width: 0; text-align: left"><b style="display: block; font-size: 13.5px; {NW}">Lácteos</b>'
            f'<span style="font-size: 12px; color: #D7E0EE">en productos participantes</span></span><b style="font-size: 19px; font-weight: 900; letter-spacing: -0.02em; white-space: nowrap">10 % menos</b></div>')
    prev = (f'<div style="width: 290px; height: 290px; flex: none; box-sizing: border-box; background: {NAVY}; border-radius: 8px; color: #fff; display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 6px; text-align: center; padding: 16px 18px"><span style="background: #fff; color: {NAVY2}; font-weight: 900; font-size: 13.5px; padding: 3px 12px; border-radius: 4px">OFERTAS DE LA SEMANA</span>'
            f'{coca}{lact}<span style="font-size: 12px; color: #D7E0EE">Hasta el 31/12 · El Molino</span></div>')
    eleg = "".join(f'<div style="display: flex; align-items: center; min-height: 34px; {ROW}">{check(n, on)}</div>' for n, on in (("Coca-Cola 2,25 L a $3.500", True), (TIT, True), ("2 × Yerba Playadito 1 kg", False), ("Fernet + Coca", False)))
    txt = ("🛒 ¡Ofertas de la semana en El Molino!<br>• Coca-Cola 2,25 L a <b>$3.500</b><br>• <b>10 % menos</b> en Lácteos, en productos participantes"
           "<br>Hasta el 31/12 o hasta agotar stock.<br>📍 Av. San Martín 1420")
    lab = lambda t, r="": f'<div style="display: flex; align-items: center; gap: 8px; font-size: 12px; font-weight: 600; color: {INK2}; margin-bottom: 3px"><span style="flex: 1">{t}</span>{r}</div>'
    m = modal("Publicar en WhatsApp", f'<div style="display: flex; gap: 16px"><div style="flex: none; width: 230px">{lab("Ofertas de la pieza · 2 de 4")}{eleg}<div style="font-size: 12px; color: {INK2}; margin-top: 6px">Solo las vigentes. Hasta 6 por pieza.</div></div>{prev}'
              f'<div style="flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 10px"><div>{lab("Formato")}{seg(["Posteo (cuadrado)", "Estado (vertical)"], 0, True)}</div>'
              f'<div>{lab("Texto", f"<span style=&quot;font-weight: 500&quot;>IA: 3 de 30 hoy</span>")}<div style="border: 1px solid {BORDE}; border-radius: 6px; padding: 8px 10px; font-size: 13.5px; line-height: 1.5">{txt}</div></div>'
              + fila(btn("Proponer el texto con IA", "sec", None, 32), f'<span style="flex: 1; font-size: 12px; color: {INK2}; line-height: 1.35">Pide el PIN del Dueño. Cada pedido cuenta en el cupo del día.</span>', al="center") + '</div></div>'
              + anot("La oferta por categoría ocupa un renglón de la pieza: la categoría, «en productos participantes» y «10 % menos», sin precios ni tachado; el amarillo sigue siendo solo el primer precio de la pieza. "
                     "Sola en la pieza, «10 % menos» va grande y en amarillo. En el texto: «• 10 % menos en Lácteos, en productos participantes», con el porcentaje en negrita. "
                     "Una oferta sin productos no se puede elegir."),
              f'<span style="font-size: 12.5px; color: {INK2}">El sistema no manda nada solo: vos lo pegás en WhatsApp.</span>' + SP + btn("Copiar la imagen", "sec") + btn("Copiar el texto", "sec") + btn("Abrir WhatsApp Web", "pri"), 980)
    return lam("Publicar una oferta por categoría en WhatsApp", izquierda("ventas", lista=afuera(BASE[:4], barra=(0, 62)), cuenta="6 de 24 · 1 para sumar", arriba=CON_VENTAS)
               + derecha(conviene(participantes(), 24), fue(kv(VENTAS) + CARTEL)), m)


LAMINAS = [("P-Oferta-categoria-nueva-1920", nueva), ("P-Oferta-categoria-selector-abierto-1920", selector), ("P-Oferta-categoria-borrador-1920", borrador),
           ("P-Oferta-categoria-errores-1920", errores), ("P-Oferta-categoria-sin-productos-1920", sin_productos), ("P-Oferta-categoria-ninguno-cumple-1920", ninguno_cumple),
           ("P-Oferta-categoria-ninguno-afuera-1920", ninguno_afuera), ("P-Oferta-categoria-sin-participantes-1920", sin_participantes), ("P-Oferta-categoria-lista-larga-1920", lista_larga),
           ("P-Oferta-categoria-con-ventas-1920", con_ventas), ("P-Oferta-categoria-terminada-1920", terminada), ("P-Oferta-categoria-se-pisa-1920", se_pisa),
           ("P-Oferta-categoria-sumarlo-1920", sumarlo), ("P-Oferta-categoria-sumarlo-error-1920", sumarlo_error), ("P-Oferta-categoria-sin-comision-1920", sin_comision),
           ("P-Ofertas-categoria-avisos-1920", ofertas), ("I-Hoy-oferta-categoria-1920", hoy),
           ("C-Venta-oferta-categoria-1920", caja_ticket), ("C-Busqueda-oferta-categoria-1920", caja_busqueda), ("C-Consultor-oferta-categoria-1920", caja_consultor),
           ("P-Cartel-categoria-nombre-largo-80mm", cartel_largo), ("P-Cartel-categoria-A4", cartel_a4), ("P-Cartel-categoria-A4-de-a-2", cartel_a4_x2), ("P-Lista-ofertas-categoria-80mm", lista_impresa),
           ("P-WhatsApp-categoria-1920", whatsapp)]

if __name__ == "__main__":
    solo = set(sys.argv[1:])
    hechas = []
    for nombre, fn in LAMINAS:
        if solo and nombre not in solo:
            continue
        ruta = os.path.join(AQUI, "project", f"{nombre}.dc.html")
        html = fn(1920).replace("</title>", " · oferta por categoría, estados que faltaban · 2026-12-31</title>", 1)
        open(ruta, "w", encoding="utf-8").write(html)
        hechas.append(nombre)
    print(len(hechas), "láminas:", " ".join(hechas))
