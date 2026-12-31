"""Ofertas nuevas (escalera, por categoría, por monto) y sorteo con cupones, a 1920.

Propuesta del 2026-12-31 (docs/propuestas/0192, segunda versión). Falta la aprobación del Dueño.
Base: project/P-Ofertas-1920, P-Oferta-1920, P-Oferta-bajo-margen-1920, P-Carteles-1920 (src/productos.py) y C-Venta-1920 (src/caja.py).

Uso: python3 -B gen.py   (escribe project/*.dc.html)
Usa las piezas del lienzo (../src) sin tocarlas. Ver: make lienzo LIENZO=<esta carpeta> PANTALLAS="…".

Todos los importes de los ejemplos se calculan acá, en centavos: la ganancia es siempre
precio − costo, y el porcentaje es sobre el costo (RN-25, RN-31).
"""
import os, random, sys
AQUI = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.join(AQUI, "..", "src"))
from gestion import *  # noqa: E402  piezas del lienzo
from caja import anot, caja_body, P  # noqa: E402
from productos import SUCIO, APAG, bigw  # noqa: E402

_tabla = tabla

TO = ["Ofertas", "Sorteos", "Ideas: se llevan juntos"]
TIPOS = ["Precio", "Por cantidad", "Escalera", "Combo", "Venta cruzada", "Por categoría", "Por monto"]
COMISION_PB = 630      # la comisión más alta cargada entre transferencia, QR y tarjeta en un pago
ROJO_F = "#FBEDEC"
GRIS = "#5B6573"


# ------------------------------------------------------------------ cuentas
def pesos(c):
    neg = c < 0
    c = abs(c)
    e, d = divmod(c, 100)
    s = f"{e:,}".replace(",", ".")
    if d:
        s += f",{d:02d}"
    return ("−" if neg else "") + "$" + s


def pct(parte, total):
    """Porcentaje con un decimal, truncado (nunca a favor de la oferta) y sin «,0»."""
    m = abs(parte) * 1000 // total
    return ("−" if parte < 0 else "") + (f"{m // 10} %" if m % 10 == 0 else f"{m // 10},{m % 10} %")


def desc(c, pb):
    """Descuento: se trunca al centavo, nunca a favor del descuento (RN-18)."""
    return c * pb // 10000


def comision(c):
    return (c * COMISION_PB + 5000) // 10000


def minimo_seguro(costo, min_pb=1000):
    return -(-costo * (10000 + min_pb) // 10000)


def gana(precio, costo):
    return f"{pesos(precio - costo)} · {pct(precio - costo, costo)}"


# ------------------------------------------------------------------ piezas chicas
def tabla(*a, **k):
    """La tabla del lienzo, sin encogerse cuando el panel está justo."""
    return _tabla(*a, **k).replace('style="border', 'style="flex: none; border', 1)


def mini(v, suf="", w=96):
    s = f'<span style="color: {INK2}; font-size: 12.5px">{suf}</span>' if suf else ""
    return f'<span style="display: inline-flex; align-items: center; gap: 4px; width: {w}px; height: 28px; border: 1px solid {BORDE}; border-radius: 6px; background: #fff; padding: 0 8px; font-weight: 500"><span style="flex: 1; text-align: right">{v}</span>{s}</span>'


def tabla2(cols, rows, h=36, label="Tabla", marcas=None):
    """Como gestion.tabla, con un estilo propio por renglón (marcas: {índice: css})."""
    marcas = marcas or {}

    def cell(c, v, head=False):
        t, wd, al = c
        ws = f"width: {wd}px; flex: none" if wd else "flex: 1; min-width: 0"
        return f'<span role="{"columnheader" if head else "cell"}" style="{ws}; text-align: {"right" if al == "r" else "left"}; {NW}">{v}</span>'
    out = f'<div role="row" style="display: flex; gap: 10px; height: 26px; align-items: center; padding: 0 12px; background: {NAVY}; color: #fff; font-size: 11.5px; font-weight: 700">' + "".join(cell(c, c[0], True) for c in cols) + '</div>'
    for i, r in enumerate(rows):
        out += f'<div role="row" style="display: flex; gap: 10px; height: {h}px; align-items: center; padding: 0 12px; {ROW}; {marcas.get(i, "")}">' + "".join(cell(c, v) for c, v in zip(cols, r)) + '</div>'
    return f'<div role="table" aria-label="{label}" style="flex: none; border: 1px solid {LINE}; border-radius: 6px; overflow: hidden; font-size: 13.5px">{out}</div>'


def sub(t, color=INK2):
    return f'<div style="font-size: 12px; color: {color}; {NW}">{t}</div>'


def tipo(i):
    return f'<div><div style="font-size: 12px; font-weight: 600; color: {INK2}; margin-bottom: 3px">Tipo de oferta</div>{seg(TIPOS, i, True)}</div>'


def agregar(t, apagado=False):
    """Botón «agregar a una lista» de la app (Boton variante agregar): borde azul lleno, fondo transparente, azul en negrita."""
    return btn(t, "sec", "plus", 32, APAG if apagado else f"background: transparent; color: {NAVY}; border: 1px solid {NAVY}; font-weight: 700")


def cantidad(n):
    """Cantidad con − 1 +, como en P-Carteles."""
    return f'<span style="display: inline-flex; align-items: center; gap: 4px">{ibtn("Uno menos", "minus")}<b style="width: 18px; text-align: center">{n}</b>{ibtn("Uno más", "plus")}</span>'


def espera(titulo, texto):
    """Aviso en tono de espera: reloj y gris, nunca el triángulo."""
    return (f'<div role="status" style="display: flex; align-items: center; gap: 10px; padding: 8px 10px; border: 1px solid #C9CED6; background: #F1F2F4; border-radius: 6px">'
            f'<span style="color: {GRIS}; display: flex">{icon("pause", 18)}</span><span style="flex: 1; min-width: 0; font-size: 13.5px"><b>{titulo}</b> <span style="color: {INK2}">{texto}</span></span></div>')


def pie(frase, boton):
    return SP + f'<div style="flex: none; display: flex; align-items: center; gap: 10px; border-top: 1px solid {LINE}; padding-top: 8px"><span style="flex: 1; font-size: 12.5px; color: {INK2}">{frase}</span>{btn(boton, "danger", None, 32)}</div>'


def pie_terminar():
    return pie("Terminarla la saca de la caja hoy. No se borra.", "Terminar la oferta")


def gris(t):
    return f'<span style="font-size: 12.5px; font-weight: 500; color: {INK2}; white-space: nowrap">{t}</span>'


def derecha(*paneles):
    return f'<div style="flex: 1; min-width: 0; min-height: 0; display: flex; flex-direction: column; gap: 12px">{"".join(paneles)}</div>'


def ficha(titulo, content, sel_tab=0, modal_html=None):
    return G(titulo, "Ofertas", "Ofertas", tabs(TO, sel_tab, btn("Volver a la lista", "sec", None, 34)), content, modal_html)


def tarjeta(n, t, d="", k="ok"):
    return f'<div style="flex: 1; border: 1px solid {LINE}; border-radius: 8px; background: #fff; padding: 10px 14px"><div style="font-size: 12.5px; font-weight: 700; color: {INK2}">{t}</div><div style="display: flex; align-items: baseline; gap: 8px"><span style="font-size: 28px; font-weight: 900; letter-spacing: -0.02em">{n}</span>{estado(d, k) if d else ""}</div></div>'


CARTEL = fila(btn("Hacer el cartel", "sec", "printer"), btn("Publicar en WhatsApp", "sec"))


# ------------------------------------------------------------------ 1 · lista de ofertas
OF = [("Coca-Cola 2,25 L a $3.500", "Precio", "Vigente", "ok", "15/12 al 31/12", "14,1 %", "46 u."),
      ("2 × Yerba Playadito 1 kg", "Por cantidad", "Vence en 2 días", "at", "01/12 al 24/12", "18 %", "31 u."),
      ("Leche La Serenísima 1 L: llevá más, pagá menos", "Escalera", "Vigente", "ok", "15/12 al 05/01", "19,5 %", "130 u."),
      ("Lácteos 10 % menos", "Por categoría", "Salió 1 producto", "at", "01/12 al 31/01", "10,7 %", "212 u."),
      ("5 % llevando $30.000 o más", "Por monto", "Salió 1 producto", "at", "10/12 al 10/01", "10,3 %", "38 tickets"),
      ("Galletitas Oreo 118 g a $1.650", "Precio", "Apagada sola: bajo el costo", "err", "12/12 al 31/12", pct(165000 - 170000, 170000), "22 u."),
      ("Fernet + Coca", "Combo", "Vigente", "ok", "20/12 al 05/01", "21 %", "12 u."),
      ("Llevando queso, salame más barato", "Venta cruzada", "Bajo tu margen", "err", "18/12 al 28/12", "7 %", "9 u."),
      ("Pan dulce a $6.900", "Precio", "Borrador", "info", "sin fechas", "25 %", "—"),
      ("3 × 2 en Jugo Tang", "Por cantidad", "Terminada", "off", "01/11 al 30/11", "22 %", "204 u.")]


def lista(_):
    cards = f'<div style="flex: none; display: flex; gap: 12px">{tarjeta("6", "Vigentes")}{tarjeta("1", "Vencen pronto", "en 2 días", "at")}{tarjeta("1", "Bajo tu margen", "revisala", "err")}{tarjeta("$38.400", "Ganaste con ofertas este mes")}</div>'
    t = tabla([("Oferta", None, "l"), ("Tipo", 120, "l"), ("Estado", 200, "l"), ("Fechas", 120, "l"), ("Ganás", 70, "r"), ("Vendido", 80, "r"), ("", 170, "r")],
              [[n, tp_, estado(e, k), f, g, v, (f'<span style="display: inline-flex; gap: 6px">{btn("Cartel", "sec", None, 28)}{btn("WhatsApp", "sec", None, 28)}</span>' if n == OF[0][0] else "")] for n, tp_, e, k, f, g, v in OF], 0, 42, "Ofertas")
    p = panel(fila(buscar("Buscar una oferta"), filtros(["Todas", "Vigentes", "Borradores", "Terminadas"], 0), al="center", gap=12)
              + aviso("err", "Sacá el cartel de Galletitas Oreo 118 g a $1.650.", "Subió el costo a $1.700: se apagó sola y la caja cobra el precio normal.", "Ya lo saqué")
              + aviso("at", "Subió el costo y 2 productos salieron solos de su oferta.", "Manteca Sancor 100 g y Azúcar Ledesma 1 kg.", "Ir a Lácteos 10 % menos")
              + t + anot("Lo nuevo: la pestaña «Sorteos», los tipos Escalera, Por categoría y Por monto, los dos avisos y los estados «Salió 1 producto» y «Apagada sola: bajo el costo». "
                         "«Oferta nueva» abre la ficha como hoy, ahora con siete tipos. En los tres tipos nuevos, «Ganás» es lo que deja el escalón o el producto que menos deja. "
                         "«Sacá el cartel» y «Ya lo saqué» son los del aviso de Hoy. Resuelta una oferta, el segundo aviso lleva a la siguiente («Ir a 5 % llevando $30.000 o más»)."), pad=12)
    return G("Lista con los tipos nuevos", "Ofertas", "Ofertas", tabs(TO, 0, btn("Imprimir carteles de las vigentes", "sec", "printer", 34) + btn("Oferta nueva", "pri", "plus", 34)), cards + p, col=True)


# ------------------------------------------------------------------ 2 y 3 · escalera
LECHE_P, LECHE_C = 185000, 138000
assert 38 * 47000 + 48 * 37000 + 44 * 27000 == 4750000 and 994 * 47000 // 10 == 4671800


def escalera_c(bajo=False):
    esc = [(175000, "2"), (165000, "3")] + ([(149000, "6")] if bajo else [])
    seguro = minimo_seguro(LECHE_C)
    rows, marcas = [], {}
    for i, (p, t) in enumerate(esc):
        ult = i == len(esc) - 1
        mal = p < seguro
        if mal:
            marcas[i] = f"background: {ROJO_F}; box-shadow: inset 4px 0 0 {RED}"
        st = estado(f"No llega a tu margen: desde {pesos(seguro)}", "err") if mal else estado("Bien", "ok")
        rows.append([f'<span style="display: inline-flex; align-items: center; gap: 6px">{mini(t, "", 52)}{"o más" if ult else ""}</span>', mini(pesos(p)[1:], "$", 104),
                     f'<b style="{"color: " + RED if mal else ""}">{gana(p, LECHE_C)}</b>', st, btn("Sacar", "sec", None, 28)])
    t = tabla2([("Llevando", 100, "l"), ("Precio por unidad", 116, "l"), ("Ganás por unidad", 122, "r"), ("", None, "l"), ("", 70, "r")], rows, 38, "Escalones", marcas)
    izq = panel(fila(field("Título", "Leche La Serenísima 1 L: llevá más, pagá menos", fid="et")) + tipo(2)
                + sec("Productos") + fila(buscar("Escaneá o buscá un producto para sumarlo"), al="center")
                + tabla([("Producto", None, "l"), ("Precio normal", 110, "r"), ("Costo", 90, "r"), ("", 70, "r")], [["Leche La Serenísima 1 L · grupo de 2", pesos(LECHE_P), pesos(LECHE_C), btn("Sacar", "sec", None, 28)]], None, 38, "Productos de la oferta")
                + sec("Precio de la oferta", gris("Llevando 1 paga el precio normal · todas las unidades llevan el precio del escalón")) + t
                + fila(field("Margen mínimo", "10", suffix="%", w=236, fid="em"), f'<span style="height: 34px; display: flex; align-items: center; gap: 8px">{agregar("Agregar un escalón", bajo)}{gris("3 de 3" if bajo else "2 de 3")}</span>')
                + (pin_row("No llega a tu margen mínimo: se activa con el PIN del Dueño y queda registrado.") if bajo else "")
                + sec("Cuándo") + fila(field("Desde", "15/12/2026", fid="ed"), field("Hasta", "05/01/2027", fid="eh"), sel("Días", "Todos los días"))
                + ("" if bajo else pie_terminar()), flex="1.25", title="Oferta nueva" if bajo else "Leche La Serenísima 1 L: llevá más, pagá menos",
                right=(estado("Borrador", "info") + SUCIO + btn("Guardar borrador", "sec", None, 32) + btn("Guardar y activar", "pri", "check", 32)) if bajo else (estado("Vigente") + btn("Guardar", "pri", "check", 32, APAG)))
    base = LECHE_P - LECHE_C

    def veces(g):
        d = (base * 100 // g + 5) // 10
        return f"{d // 10},{d % 10} veces más"
    conv = [["1", f"<b>{pesos(base)}</b>", "—"]] + [[t + (" o más" if i == len(esc) - 1 else ""), f"<b>{pesos(p - LECHE_C)}</b>", veces(p - LECHE_C)] for i, (p, t) in enumerate(esc)]
    peor = esc[-1][0] - LECHE_C
    der = derecha(panel(bigw(f"{pesos(peor)} por unidad", "Ganás en el escalón más barato") + tabla([("Llevando", None, "l"), ("Ganás por unidad", 130, "r"), ("Para ganar lo mismo vendé", 190, "r")], conv, None, 32, "Escalón por escalón")
                        + kv([("Venías vendiendo", "14,2 u. por día")])
                        + (aviso("err", "El escalón de 6 no conviene.", "Tendrías que vender 4,3 veces más.") if bajo else aviso("ok", "Conviene.", "Vendés 18,6 por día.")), title="¿Conviene?", flex="none"),
                  panel((nota("Todavía no tuvo ventas.") if bajo else kv([("Tickets que llevaron 1 · 2 · 3 o más", "38 · 24 · 13"), ("Vendidas en 7 días", "130 u. · 18,6 por día"), ("Antes de la oferta", "14,2 por día"), ("Ganaste con la oferta", "$47.500"), ("Habrías ganado sin ella", "$46.718")])
                        + CARTEL)
                        + anot("Hasta 3 escalones, desde 2 unidades, cada uno más barato que el anterior. No admite pesables, productos de precio libre ni packs. "
                               + ("Es una oferta nueva, con los dos botones de siempre. «Guardar y activar» sin PIN dice «El escalón de 6 o más pide al menos $1.518.» y no guarda. Con 3 escalones, «Agregar un escalón» queda apagado." if bajo else "El margen se controla en cada escalón: se ve en pesos y sobre el costo.")), title="Cómo le fue"))
    return izq + der


def escalera(_): return ficha("Escalera", escalera_c())
def escalera_bajo(_): return ficha("Escalera · un escalón bajo tu margen", escalera_c(True))


# ------------------------------------------------------------------ 4 · por categoría
LACTEOS = [("Leche La Serenísima 1 L", 185000, 138000), ("Leche La Serenísima descremada 1 L", 185000, 138000), ("Leche Ilolay 1 L", 165000, 129000),
           ("Yogur Yogurísimo bebible 1 kg", 290000, 210000), ("Yogur Ser firme 190 g", 110000, 78000), ("Manteca La Serenísima 200 g", 320000, 260000),
           ("Crema La Serenísima 350 ml", 360000, 270000), ("Dulce de leche La Serenísima 400 g", 290000, 205000), ("Queso crema Casancrem 290 g", 340000, 250000),
           ("Queso rallado La Paulina 120 g", 260000, 190000), ("Leche chocolatada Cindor 1 L", 270000, 200000), ("Postre Serenito 100 g", 90000, 62000),
           ("Ricota Tregar 500 g", 310000, 235000), ("Leche en polvo Nido 400 g", 590000, 470000), ("Flan Sancor 120 g", 95000, 69000),
           ("Yogur La Paulina con cereales", 125000, 90000), ("Leche larga vida Sancor 1 L", 175000, 134000), ("Queso untable Tholem 190 g", 245000, 180000)]
M_MARGEN, M_COMISION, M_COSTO, M_NUEVO = ("No llega a tu margen", "err"), ("No cubre la comisión", "err"), ("Sin costo cargado", "off"), ("Nuevo en la categoría", "info")


def afuera_tabla(pb, filas, label):
    """filas: (producto, precio, costo o None, costo estimado?, (motivo, clase), detalle del costo, acción)."""
    rows = []
    for n, p, c, est, (motivo, k), det, acc in filas:
        con = p - desc(p, pb)
        costo = "—" if c is None else pesos(c) + (sub("estimado") if est else "") + (sub(det, AMB) if det else "")
        queda = "—" if c is None or est else gana(con, c) + (sub(f"comisión: {pesos(con - comision(con) - c)}", RED) if motivo == M_COMISION[0] else "")
        rows.append([f'<div style="{NW}">{n}</div><div style="margin-top: 1px">{estado(motivo, k)}</div>', pesos(p), f"<b>{pesos(con)}</b>", costo, queda, acc])
    return tabla2([("Producto y motivo", None, "l"), ("Precio", 70, "r"), (f"Con el {pb // 100} %", 80, "r"), ("Costo", 92, "r"), ("Quedaría", 134, "r"), ("", 86, "r")], rows, 46, label)


def cumple(p, c, pb, min_pb):
    con = p - desc(p, pb)
    return con >= minimo_seguro(c, min_pb), con - comision(con) >= c


def categoria(_):
    pb, mn = 1000, 500
    part = sorted(((n, p, c, p - desc(p, pb)) for n, p, c in LACTEOS), key=lambda x: (x[3] - x[2]) * 10000 // x[2])
    assert all(cumple(p, c, pb, mn) == (True, True) for _, p, c, _ in part) and len(part) == 18
    afuera = [("Manteca Sancor 100 g", 170000, 145000, False, M_COMISION, "subió el 20/12", ""),
              ("Leche La Martona 1 L", 150000, 130000, False, M_MARGEN, "", ""),
              ("Dulce de leche Ilolay 1 kg", 520000, 450000, False, M_MARGEN, "", ""),
              ("Yogur casero La Granja 1 L", 240000, 170000, True, M_COSTO, "", ""),
              ("Queso fresco, el kilo", 580000, None, False, M_COSTO, "", ""),
              ("Flan Ser 2 u.", 130000, 90000, False, M_NUEVO, "", btn("Sumarlo", "sec", None, 28))]
    assert cumple(170000, 145000, pb, mn) == (True, False) and not cumple(150000, 130000, pb, mn)[0] and not cumple(520000, 450000, pb, mn)[0] and cumple(130000, 90000, pb, mn) == (True, True)
    izq = panel(fila(field("Título", "Lácteos 10 % menos", fid="ct")) + tipo(5)
                + fila(sel("Categoría", "Lácteos"), field("Descuento", "10", suffix="%", fid="cd"), field("Margen mínimo", "5", suffix="%", fid="cm"))
                + sec("Cuándo") + fila(field("Desde", "01/12/2026", fid="c1"), field("Hasta", "31/01/2027", fid="c2"), sel("Días", "Martes y jueves"))
                + sec("Quedan afuera solos", gris("6 de 24"))
                + afuera_tabla(pb, afuera, "Quedan afuera")
                + pie_terminar(), flex="1.25", title="Lácteos 10 % menos", right=estado("Vigente") + btn("Guardar", "pri", "check", 32, APAG))
    n0, p0, c0, con0 = part[0]
    n9, p9, c9, con9 = part[-1]
    rows = [[n, pesos(p), f"<b>{pesos(con)}</b>", gana(con, c)] for n, p, c, con in part[:5]]
    conv = panel(bigw(f"{pesos(con0 - c0)} por unidad", f"El que menos deja: {n0}")
                 + kv([("Participan", "18 de 24 productos"), (f"El que más deja: {n9}", gana(con9, c9)),
                       (f"Con la comisión más alta (tarjeta en un pago, {pct(COMISION_PB, 10000)}) te quedan", f"{pesos(con0 - comision(con0) - c0)} por unidad")])
                 + tabla([("Los 5 que menos dejan", None, "l"), ("Precio", 76, "r"), ("Con el 10 %", 84, "r"), ("Ganás", 116, "r")], rows, None, 30, "Los que menos dejan"), title="¿Conviene?", flex="none")
    fue = panel(kv([("Vendidas en 6 días de oferta", "212 u."), ("Antes, en 6 martes y jueves", "120 u."), ("Ganaste con la oferta", "$68.900"), ("Habrías ganado sin ella", "$67.200")])
                + CARTEL
                + anot("No se puede forzar bajo tu margen: acá no hay PIN. Participa solo el que tiene costo real, conserva tu margen mínimo y no queda bajo el costo cobrando con la comisión más alta. "
                       "Si sube un costo, pasa solo a «Quedan afuera» con la fecha; si vuelve a cumplir, aparece «Sumarlo». El cartel dice «en productos participantes»."), title="Cómo le fue")
    return ficha("Oferta por categoría", izq + derecha(conv, fue))


# ------------------------------------------------------------------ 5 y 9 · por monto: un mismo ticket en la ficha y en la caja
# (cantidad, producto, detalle, precio del renglón, costo del renglón, rubro, por qué no recibe el 5 % o None)
TK = [("2", "Coca-Cola 2,25 L", "Oferta · $3.500 c/u", 700000, 600160, "Almacén", "Ya tiene oferta"),
      ("1", "Yerba Playadito 1 kg", "$4.650 c/u", 465000, 340000, "Almacén", None),
      ("0,300 kg", "Jamón cocido Paladini", "$14.900 el kilo", 447000, 312000, "Fiambrería", None),
      ("1", "Pan lactal Fargo blanco", "$3.200 c/u", 320000, 235000, "Panadería", None),
      ("0,725 kg", "Tomate redondo", "$2.400 el kilo", 174000, 108750, "Verdulería", None),
      ("3", "Leche La Serenísima 1 L", "$1.850 c/u", 555000, 414000, "Almacén", None),
      ("0,450 kg", "Banana", "$2.200 el kilo", 99000, 63000, "Verdulería", None),
      ("1", "Azúcar Ledesma 1 kg", "$1.400 c/u", 140000, 129000, "Almacén", "No llega a tu margen"),
      ("1", "Galletitas Criollitas 3 u.", "$2.350 c/u", 235000, 170000, "Almacén", None)]
MONTO, MONTO_PB = 3000000, 500
T_ANTES = sum(x[3] for x in TK[:7])                       # antes de sumar los dos últimos
T_TOTAL = sum(x[3] for x in TK)
T_BASE = sum(x[3] for x in TK if x[6] is None)
T_DESC = sum(desc(x[3], MONTO_PB) for x in TK if x[6] is None)
T_PAGA = T_TOTAL - T_DESC
T_COSTO = sum(x[4] for x in TK)
assert T_ANTES == 2760000 and T_TOTAL >= MONTO and T_DESC == desc(T_BASE, MONTO_PB)
assert all(cumple(x[3], x[4], MONTO_PB, 1000) == (True, True) for x in TK if x[6] is None)
assert not cumple(TK[7][3], TK[7][4], MONTO_PB, 1000)[0]


def monto(_):
    afuera = [("Azúcar Ledesma 1 kg", 140000, 129000, False, M_MARGEN, "subió el 19/12", ""),
              ("Aceite Natura 900 ml", 340000, 305000, False, M_MARGEN, "", ""),
              ("Huevos maple", 690000, 610000, False, M_MARGEN, "", ""),
              ("Papa negra, el kilo", 110000, 70000, True, M_COSTO, "", ""),
              ("Pan francés, el kilo", 280000, None, False, M_COSTO, "", "")]
    for n, p, c, *_ in afuera[:3]:
        assert not cumple(p, c, MONTO_PB, 1000)[0]
    izq = panel(fila(field("Título", "5 % llevando $30.000 o más", fid="mt")) + tipo(6)
                + fila(field("Llevando desde", "30.000", suffix="$", fid="m1"), field("Descuento", "5", suffix="%", fid="m2"), field("Margen mínimo", "10", suffix="%", fid="m3"))
                + sec("Cuándo") + fila(field("Desde", "10/12/2026", fid="m4"), field("Hasta", "10/01/2027", fid="m5"), sel("Días", "Todos los días"))
                + sec("Quedan afuera solos", gris("64 de 1.312 · 41 no llegan a tu margen · 19 sin costo cargado · 4 de precio libre"))
                + afuera_tabla(MONTO_PB, afuera, "Quedan afuera")
                + anot("Se ven primero los que más se venden; la lista se desplaza. El monto cuenta el ticket entero, con las ofertas ya aplicadas y sin señas ni envases. "
                       "El 5 % baja solo en los renglones que participan y no tienen otra oferta ni descuento propio. No se puede forzar bajo tu margen.")
                + pie_terminar(), flex="1.25", title="5 % llevando $30.000 o más", right=estado("Vigente") + btn("Guardar", "pri", "check", 32, APAG))
    rows = []
    for c, n, det, p, co, r, no in TK:
        d = desc(p, MONTO_PB) if no is None else 0
        rows.append([f"{c} · {n}" if "kg" in c else f"{c} {n}", pesos(p), gris(no) if no else pesos(-d), f"<b>{pesos(p - d - co)}</b>"])
    g = T_PAGA - T_COSTO
    conv = panel(bigw(pesos(g), f"Ganás con este ticket de ejemplo · {pct(g, T_COSTO)} sobre el costo")
                 + tabla([("Producto", None, "l"), ("Importe", 80, "r"), ("5 %", 140, "r"), ("Ganás", 84, "r")], rows, None, 28, "Ejemplo de un ticket")
                 + kv([("Total del ticket", pesos(T_TOTAL)), (f"5 % sobre {pesos(T_BASE)}", pesos(-T_DESC)), ("El cliente paga", pesos(T_PAGA)), ("Sin el descuento ganabas", pesos(T_TOTAL - T_COSTO)),
                       (f"Con la comisión más alta (tarjeta en un pago, {pct(COMISION_PB, 10000)}) te quedan", pesos(g - comision(T_PAGA)))]), title="¿Conviene?", flex="none")
    fue = panel(kv([("Tickets de $30.000 o más por día", "3,2 · antes 2,1"), ("Descontaste en 38 tickets", "$41.800")]) + CARTEL, title="Cómo le fue")
    return ficha("Descuento por monto", izq + derecha(conv, fue))


def renglones(items, ajuste=""):
    out = ""
    for i, (c, d, det, p, _, r, _) in enumerate(items):
        last = i == len(items) - 1
        bg = f"background: {SEL}; box-shadow: inset 4px 0 0 {NAVY}" if last else ""
        ctl = f'<span style="display: flex; gap: 4px">{ibtn("Quitar uno", "minus")}{ibtn("Sumar uno", "plus")}</span>' if last else ""
        quitar = (f'<button type="button" aria-label="Quitar del ticket" title="Quitar del ticket" style="width: 26px; height: 26px; flex: none; margin-left: 2px; border-radius: 5px; border: 1px solid #D9A19C; background: #fff; color: {RED}; display: flex; align-items: center; justify-content: center">{icon("x", 14)}</button>' if last else '<span style="width: 26px; flex: none; margin-left: 2px"></span>')
        out += (f'<div role="row" style="display: flex; align-items: center; gap: 10px; height: 38px; padding: 0 14px; {ROW}; {bg}">'
                f'{chip(r)}<span style="width: 68px; flex: none; font-weight: 700; text-align: right">{c}</span>'
                f'<span style="flex: 1; min-width: 0; font-weight: {700 if last else 500}; white-space: nowrap; overflow: hidden; text-overflow: ellipsis">{d}</span>'
                f'{ctl}<span style="width: 118px; flex: none; color: {INK2}; font-size: 12.5px; text-align: right; white-space: nowrap">{det}</span>'
                f'<span style="width: 92px; flex: none; text-align: right; font-weight: 700">{pesos(p)}</span>{quitar}</div>')
    return out + ajuste


def caja_falta(_):
    falta = MONTO - T_ANTES
    # La tarjeta de la venta cruzada (TarjetaCruzada.svelte): texto en negrita y la cruz «No, gracias». Acá no hay «Agregar».
    cruz = f'<button type="button" aria-label="No, gracias" title="No, gracias" style="width: 30px; height: 30px; flex: none; border: 1px solid transparent; border-radius: 6px; background: transparent; color: {NAVY}; display: flex; align-items: center; justify-content: center">{icon("x", 16)}</button>'
    a = (f'<div role="status" aria-label="Oferta" style="display: flex; align-items: center; gap: 10px; padding: 8px 10px; border: 1px solid #C9D6EA; background: {INFO}; border-radius: 6px">'
         f'<span style="color: {NAVY}; display: flex">{icon("info", 18)}</span><span style="flex: 1; min-width: 0; font-size: 13.5px"><b>Le faltan {pesos(falta)} para el 5 % de descuento.</b></span>{cruz}</div>')
    b = caja_body(1536, centro=renglones(TK[:7]), aviso_html=a, total=pesos(T_ANTES)).replace("Total · 11 artículos · 0,925 kg", "Total · 10 artículos · 1,475 kg")
    return P("Venta · falta poco para el descuento por monto", 1536, b)


def caja_monto(_):
    aj = (f'<div role="row" style="display: flex; align-items: center; gap: 10px; height: 38px; padding: 0 14px; {ROW}">'
          f'<span style="width: 20px; flex: none; display: flex; justify-content: center; color: {INK2}">{icon("percent", 16)}</span><span style="width: 68px; flex: none"></span>'
          f'<span style="flex: 1; min-width: 0; font-weight: 500; {NW}">Descuento 5 % por llevar $30.000 o más</span>'
          f'<span style="width: 118px; flex: none; color: {INK2}; font-size: 12.5px; text-align: right; white-space: nowrap">sobre {pesos(T_BASE)}</span>'
          f'<span style="width: 92px; flex: none; text-align: right; font-weight: 700">{pesos(-T_DESC)}</span><span style="width: 26px; flex: none; margin-left: 2px"></span></div>')
    nota_ = f'<div style="margin: 0 12px 10px">' + anot("El descuento va en un solo renglón con la suma, último, igual que en el ticket impreso, y se recalcula solo. Si el ticket baja de $30.000, se va y vuelve la tarjeta «Le faltan…». "
                                                         "La tarjeta es la de la venta cruzada, con la cruz «No, gracias» y sin «Agregar»; sale desde el 90 % del monto, no frena nada y se ve un solo aviso: el que más le ahorra al cliente. "
                                                         "Un descuento a mano al total no se suma: vale el mayor de los dos. El cajero no ve costos.") + '</div>'
    b = caja_body(1536, centro=renglones(TK, aj), aviso_html=None, total=pesos(T_PAGA)).replace("Total · 11 artículos · 0,925 kg", "Total · 12 artículos · 1,475 kg")
    b = b.replace('<div style="display: flex; gap: 8px; align-items: center; padding: 0 12px 10px; ">', nota_ + '<div style="display: flex; gap: 8px; align-items: center; padding: 0 12px 10px; ">', 1)
    assert "Nota de diseño" in b
    return P("Venta · descuento por monto aplicado", 1536, b)


# ------------------------------------------------------------------ papeles de 80 mm (576 puntos, blanco y negro, sin marco)
PREMIO = [("Fernet Branca 750 ml", 1, 980000), ("Coca-Cola 2,25 L", 2, 300080), ("Pan dulce Arcor 500 g", 1, 460000), ("Sidra Real 720 ml", 1, 210000)]
PREMIO_COSTO = sum(q * c for _, q, c in PREMIO)
NETA_PB = 2100         # de cada $100 vendidos quedan $21, ya sin comisiones (últimos 30 días)
VENTAS_DE_MAS = -(-PREMIO_COSTO * 10000 // NETA_PB // 100) * 100     # redondeado hacia arriba, al peso
assert VENTAS_DE_MAS * NETA_PB // 10000 >= PREMIO_COSTO


def qr_muestra(lado=264):
    n, rnd = 29, random.Random(192)
    m = lado / n
    on = [[rnd.random() < .48 for _ in range(n)] for _ in range(n)]
    for ox, oy in ((0, 0), (n - 7, 0), (0, n - 7)):
        for y in range(-1, 8):
            for x in range(-1, 8):
                if 0 <= ox + x < n and 0 <= oy + y < n:
                    on[oy + y][ox + x] = 0 <= x < 7 and 0 <= y < 7 and (x in (0, 6) or y in (0, 6) or (2 <= x <= 4 and 2 <= y <= 4))
    r = "".join(f'<rect x="{x * m:.2f}" y="{y * m:.2f}" width="{m + .3:.2f}" height="{m + .3:.2f}"/>' for y in range(n) for x in range(n) if on[y][x])
    return (f'<div style="position: relative; width: {lado}px; height: {lado}px"><svg aria-hidden="true" width="{lado}" height="{lado}" viewBox="0 0 {lado} {lado}" fill="#000">{r}</svg>'
            f'<div style="position: absolute; left: 50%; top: 50%; transform: translate(-50%, -50%); background: #fff; border: 4px solid #000; padding: 6px 14px; font-size: 22px; font-weight: 900; white-space: nowrap; text-align: center; line-height: 1.15">QR DE MUESTRA</div></div>')


RAYA = '<div style="height: 4px; background: #000; margin: 18px 0"></div>'
PAPEL = "width: 576px; background: #fff; color: #000; font-family: Inter, sans-serif; text-align: center; padding: 20px 20px 28px; line-height: 1.25; font-variant-numeric: tabular-nums"


def cupon(numeros=("0212", "0213", "0214"), origen="Ticket 004871 · 02/01/2027 12:14", reimpresion=False, nombre="CANASTA DE REYES"):
    premio = "".join(f'<div>{q} {n}</div>' for n, q, _ in PREMIO)
    nums = "".join(f'<span style="font-size: 64px; font-weight: 900; letter-spacing: -0.05em; line-height: 1.1">{x}</span>' for x in numeros)
    re = '<div style="background: #000; color: #fff; font-size: 26px; font-weight: 900; letter-spacing: .08em; padding: 6px 0; margin-bottom: 14px">REIMPRESIÓN</div>' if reimpresion else ""
    return (f'<div style="{PAPEL}">{re}'
            f'<div style="font-size: 26px; font-weight: 800">EL MOLINO</div>'
            f'<div style="font-size: 44px; font-weight: 900; letter-spacing: -0.02em; line-height: 1.1; margin-top: 6px; text-wrap: balance">{nombre}</div>'
            f'<div style="font-size: 26px; font-weight: 700; margin-top: 6px">Se sortea el miércoles 06/01/2027</div>{RAYA}'
            f'<div style="font-size: 22px; font-weight: 800">PREMIO</div><div style="font-size: 26px; font-weight: 500">{premio}</div>{RAYA}'
            f'<div style="font-size: 22px; font-weight: 800">{"TUS NÚMEROS" if len(numeros) > 1 else "TU NÚMERO"}</div>'
            f'<div style="display: flex; flex-wrap: wrap; justify-content: center; gap: 0 32px">{nums}</div>'
            f'<div style="font-size: 22px; font-weight: 600; margin-top: 4px">{origen}</div>{RAYA}'
            f'<div style="display: flex; justify-content: center">{qr_muestra()}</div>'
            f'<div style="font-size: 26px; font-weight: 700; margin-top: 10px">Entrá al grupo de WhatsApp:<br>ofertas y el número ganador</div>{RAYA}'
            f'<div style="font-size: 26px; font-weight: 500">El premio se retira hasta el 13/01/2027<br>con este cupón.</div>'
            f'<div style="font-size: 26px; font-weight: 900; margin-top: 12px">SIN OBLIGACIÓN DE COMPRA</div></div>')


def papel(titulo, html, alto):
    return page(titulo, 576, html, "#fff", "#000", h=alto)


def cupon_lamina(_): return papel("Cupón del sorteo · 80 mm (576 puntos)", cupon(), 1076)
def cupon_reimpresion(_): return papel("Cupón del sorteo · reimpresión · 80 mm", cupon(("0205",), "Ticket 004861 · 02/01/2027 10:47", True), 1136)
def cupon_gratis(_): return papel("Cupón gratis, un solo número · 80 mm", cupon(("0211",), "Cupón gratis · 02/01/2027 11:52", nombre="CANASTA DE REYES Y DE AÑO NUEVO"), 1126)


def cartel_categoria(_):
    c = (f'<div style="{PAPEL}">'
         f'<div style="font-size: 40px; font-weight: 900; letter-spacing: .1em">OFERTA</div>{RAYA}'
         f'<div style="font-size: 76px; font-weight: 900; letter-spacing: -0.02em; line-height: 1.05">LÁCTEOS</div>'
         f'<div style="font-size: 190px; font-weight: 900; letter-spacing: -0.04em; line-height: 1">10 %</div>'
         f'<div style="font-size: 76px; font-weight: 900; letter-spacing: -0.02em; line-height: 1">MENOS</div>'
         f'<div style="font-size: 32px; font-weight: 700; margin-top: 14px">en productos participantes</div>{RAYA}'
         f'<div style="font-size: 32px; font-weight: 800">Martes y jueves</div>'
         f'<div style="font-size: 26px; font-weight: 500">hasta el 31/01/2027</div></div>')
    return papel("Cartel de oferta por categoría · 80 mm (576 puntos)", c, 640)


# ------------------------------------------------------------------ sorteos
def sorteo_marco(titulo, content, modal_html=None, lista_=False, col=False):
    right = btn("Sorteo nuevo", "pri", "plus", 34) if lista_ else btn("Volver a la lista", "sec", None, 34)
    return G(titulo, "Ofertas · Sorteos", "Ofertas", tabs(TO, 1, right), content, modal_html, col=col)


SORTEOS = [("Canasta de Reyes", ("En marcha", "ok"), "26/12 al 05/01", "06/01", "211", pesos(PREMIO_COSTO), "—"),
           ("Canasta navideña", ("Premio retirado", "ok"), "10/12 al 23/12", "24/12", "187", "$18.900", "0093"),
           ("Día de la Madre", ("Suspendido", "off"), "05/10 al 17/10", "18/10", "64", "$15.300", "—"),
           ("Vuelta al cole", ("Borrador", "info"), "sin fechas", "—", "—", "$9.450", "—")]


def sorteos(_):
    cards = f'<div style="flex: none; display: flex; gap: 12px">{tarjeta("211", "Números en juego")}{tarjeta("06/01", "Se sortea", "en 4 días", "t")}{tarjeta(pesos(PREMIO_COSTO), "El premio te cuesta")}</div>'
    t = tabla([("Sorteo", None, "l"), ("Estado", 170, "l"), ("Compras", 140, "l"), ("Se sortea", 90, "l"), ("Números", 80, "r"), ("Premio", 110, "r"), ("Ganador", 90, "r")],
              [[n, estado(*e), f, s, nu, c, g] for n, e, f, s, nu, c, g in SORTEOS], 0, 42, "Sorteos")
    p = panel(fila(buscar("Buscar un sorteo"), filtros(["Todos", "En marcha", "Borradores", "Terminados"], 0), al="center", gap=12) + t
              + anot("Enter o doble clic abre el sorteo. Las tarjetas son del sorteo en marcha; sin ninguno en marcha, no están. Hay uno solo en marcha por vez: con otro activo, "
                     "«Guardar y activar» dice «Ya hay un sorteo en marcha: Canasta de Reyes.» Otros estados: «Listo para sortear», «Sorteado · sin retirar». Error: «No se pudieron cargar los sorteos. Probá de nuevo.»"), pad=12)
    return sorteo_marco("Lista de sorteos", cards + p, lista_=True, col=True)


def sorteos_vacio(_):
    p = panel(fila(buscar("Buscar un sorteo"), filtros(["Todos", "En marcha", "Borradores", "Terminados"], 0), al="center", gap=12)
              + vacio("tag", "Todavía no armaste ningún sorteo.", "Empezá con «Sorteo nuevo».") , pad=12)
    return sorteo_marco("Lista de sorteos · vacía", p, lista_=True, col=True)


def costo_panel():
    return panel(bigw(pesos(PREMIO_COSTO), "El premio te cuesta")
                 + kv([("De cada $100 que vendiste este mes te quedaron, ya sin comisiones", pesos(NETA_PB)), ("Se paga con", f"{pesos(VENTAS_DE_MAS)} de ventas de más")]), title="¿Cuánto te cuesta?", flex="none")


def sorteo_nuevo(_):
    rows = [[n, cantidad(q), pesos(c), f"<b>{pesos(q * c)}</b>", btn("Sacar", "sec", None, 28)] for n, q, c in PREMIO]
    izq = panel(fila(field("Nombre", "Canasta de Reyes", fid="sn"))
                + sec("Premio") + fila(buscar("Escaneá o buscá un producto para sumarlo al premio"), al="center")
                + tabla([("Producto", None, "l"), ("Cantidad", 90, "l"), ("Costo", 90, "r"), ("Te cuesta", 100, "r"), ("", 70, "r")], rows, None, 38, "Premio")
                + sec("Cuándo") + fila(field("Compras desde", "26/12/2026", fid="s1"), field("Compras hasta", "05/01/2027", fid="s2"), field("Se sortea el", "06/01/2027", fid="s3"), field("Plazo para retirar", "7", suffix="días", fid="s4"))
                + sec("Números") + fila(field("Un número cada", "10.000", suffix="$", fid="s5"), field("Tope por compra", "5", suffix="números", fid="s6"))
                + f'<p style="margin: -4px 0 0; font-size: 12.5px; color: {INK2}">Una compra de $9.999 no lleva número · $35.000 lleva 3 · $80.000 lleva 5.</p>'
                + sec("Grupo de WhatsApp") + fila(field("Enlace del grupo, para el QR del cupón (opcional)", "https://chat.whatsapp.com/Ejemplo0192ElMolino", fid="s7"))
                + SP + pin_row("Guardar un sorteo pide el PIN del Dueño y queda registrado."),
                flex="1.25", title="Sorteo nuevo", right=estado("Borrador", "info") + SUCIO + btn("Guardar borrador", "sec", None, 32) + btn("Guardar y activar", "pri", "check", 32))
    prev = (f'<div style="flex: 1; min-height: 0; display: flex; gap: 12px"><div style="flex: none; background: {BG}; border: 1px solid {LINE}; border-radius: 6px; padding: 12px; align-self: flex-start; display: flex; overflow: hidden">'
            f'<div style="width: 230px; height: 430px; overflow: hidden; border: 1px solid {LINE}"><div style="width: 576px; transform: scale(.4); transform-origin: 0 0">{cupon()}</div></div></div>'
            f'<div style="flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 10px">'
            + anot("El cupón se arma solo con estos datos y sale aparte del ticket: uno por compra, con todos sus números. El QR de la vista es de muestra.")
            + anot("Errores, bajo cada campo: «El enlace tiene que empezar con https://chat.whatsapp.com/ o https://whatsapp.com/channel/.» · «El sorteo va después del último día de compras.» · «Sumá al menos un producto al premio.» · «Ese producto no tiene costo cargado.»")
            + anot("Sin enlace, el cupón sale sin QR. Cuenta lo pagado en el momento: lo fiado no suma. Con ventas ya hechas solo se cambian el nombre y el enlace.") + '</div></div>')
    return sorteo_marco("Sorteo nuevo", izq + derecha(costo_panel(), panel(prev, title="Así sale el cupón")))


# (cuándo, ticket, total, números, aclaración, clase, botón)
VENTAS = [("02/01 12:14", "004871", "$35.000", "0212 a 0214", "", "", ""),
          ("02/01 11:52", "Cupón gratis", "—", "0211", "", "", ""),
          ("02/01 11:30", "004866", "$80.000", "0206 a 0210", "Tope de 5", "", ""),
          ("02/01 10:47", "004861", "$12.400", "0205", "Sin imprimir", "at", "Reimprimir"),
          ("02/01 10:05", "004858", "$40.000", "0203 y 0204", "Fiado $15.000: no suma", "", ""),
          ("31/12 19:38", "004851", "$25.000", "0200 y 0201 · <s>0202</s>", "Devolvió $10.000: 1 anulado", "off", ""),
          ("31/12 19:02", "004846", "$10.150", "0199", "", "", ""),
          ("31/12 18:40", "004840", "$47.300", "0195 a 0198", "", "", ""),
          ("31/12 18:11", "004838", "$18.700", "<s>0194</s>", "Venta anulada: 1 anulado", "off", ""),
          ("31/12 17:55", "004833", pesos(T_PAGA), "0191 a 0193", "", "", "")]


def sorteo_c(momento):
    """momento: 'marcha' (02/01), 'sortear' (06/01, detrás de una ventana) o 'ganador' (06/01, ya elegido)."""
    cards = f'<div style="flex: none; display: flex; gap: 12px">{tarjeta("211", "Números en juego")}{tarjeta("3", "Anulados")}{tarjeta("91", "Ventas que participaron")}{tarjeta("6", "Cupones gratis")}</div>'
    marcha = momento == "marcha"

    def acl(t, k, b):
        e = "" if not t else (estado(t, k) if k else gris(t))
        return f'<span style="display: flex; align-items: center; gap: 10px">{e}{btn(b, "sec", None, 28) if b else ""}</span>'
    rows = [[a, b, c, f"<b>{d}</b>", acl(t, k, bt)] for a, b, c, d, t, k, bt in VENTAS]
    t = tabla([("Cuándo", 96, "l"), ("Ticket", 96, "l"), ("Total", 90, "r"), ("Números", 160, "l"), ("", None, "l")], rows, None, 38, "Ventas y cupones")
    st = {"marcha": estado("En marcha"), "sortear": estado("Listo para sortear", "info"), "ganador": estado("Sorteado · sin retirar", "t")}[momento]
    acc = (gris("Hoy 2 de 10") + btn("Imprimir un cupón gratis", "sec", "printer", 32)) if marcha else ""
    izq = panel(fila(buscar("Buscar por número o por ticket"), al="center") + t
                + (pie("Suspenderlo deja de entregar números. Se puede reanudar.", "Suspender el sorteo") if momento != "ganador" else ""),
                flex="1.25", title="Canasta de Reyes", right=st + acc)
    if momento == "ganador":
        g = panel(bigw("0147", "Número ganador")
                  + kv([("Ticket", "004655 · 30/12 11:20 · $42.300"), ("Elegido", "06/01 10:05 · Carlos"), ("Se retira hasta el", "13/01/2027")])
                  + espera("Todavía no lo retiraron.", "Quedan 7 días.")
                  + fila(btn("Marcar el premio como retirado", "pri", "check"), btn("Elegir otro ganador", "sec", None, 36, APAG), gris("Desde el 14/01"), al="center")
                  + anot("Al marcarlo retirado dice «Retirado el 08/01 16:20» con la tilde verde, y los 4 productos salen del stock como consumo interno, con el motivo «Premio de sorteo». "
                         "«Elegir otro ganador» se prende el 14/01 si nadie lo retiró, o antes si una devolución anula el 0147; el anterior queda registrado. Después del sorteo, «Reimprimir» pide el PIN del Dueño."), title="Ganador")
    else:
        g = panel(kv([("Compras hasta", "05/01/2027"), ("Se sortea el", "06/01/2027"), ("Se retira hasta el", "13/01/2027")])
                  + fila(btn("Elegir el ganador", "pri", None, 36, APAG if marcha else ""), gris("Se elige desde el 06/01") if marcha else "", al="center")
                  + (anot("Primero lo último. Un número anulado va tachado y no puede ganar. Si la impresora falló, el número vale igual; «Reimprimir» saca el cupón con los mismos números y «REIMPRESIÓN». "
                          "Cuenta lo pagado en el momento: lo fiado no suma. El cupón gratis lleva un solo número y se imprime solo mientras dura el sorteo; pasado el tope del día («Hoy 10 de 10») pide el PIN del Dueño. "
                          "Vacío: «Todavía no se entregó ningún número.»") if marcha else ""), title="Ganador")
    return (f'<div style="flex: 1; min-width: 0; min-height: 0; display: flex; flex-direction: column; gap: 12px">{cards}'
            f'<div style="flex: 1; min-height: 0; display: flex; gap: 12px">{izq}{derecha(costo_panel(), g)}</div></div>')


def sorteo_marcha(_): return sorteo_marco("Sorteo en marcha", sorteo_c("marcha"))


def sorteo_sortear(_):
    cuerpo = (kv([("Números entregados", "214"), ("De cupones gratis", "6"), ("Anulados", "3"), ("Entran al sorteo", "211")], True)
              + f'<p style="margin: 0; font-size: 13.5px">El ganador queda guardado y <b>no se puede volver a sortear</b>.</p>' + pin_row())
    m = modal("Elegir el ganador de «Canasta de Reyes»", cuerpo, SP + btn("Volver", "sec") + btn("Elegir el ganador", "pri", "check"), 480)
    return sorteo_marco("Elegir el ganador", sorteo_c("sortear"), m)


def sorteo_suspender(_):
    cuerpo = (f'<p style="margin: 0; font-size: 13.5px">Deja de entregar números. Los <b>214 entregados se conservan</b>. Lo podés reanudar hasta el 05/01.</p>'
              + fila(field("Motivo", "Se rompió la heladera: no llego con el premio", fid="sm")) + pin_row())
    m = modal("Suspender «Canasta de Reyes»", cuerpo, SP + btn("Volver", "sec") + btn("Suspender el sorteo", "pri"), 480)
    m = f'<div style="display: flex; flex-direction: column; gap: 10px; width: 480px">{m}<div style="background: #fff; border-radius: 6px; padding: 8px 10px">' + anot("Sin motivo: «Escribí el motivo.» PIN equivocado: «Ese PIN no es el del Dueño. Te quedan 3 intentos.» Suspendido, el estado dice «Suspendido» con el círculo tachado, el motivo se lee en el pie y el botón pasa a «Reanudar el sorteo», que pide el PIN y se apaga pasado el último día de compras.") + '</div></div>'
    return sorteo_marco("Suspender el sorteo", sorteo_c("marcha"), m)


def sorteo_ganador(_): return sorteo_marco("Ganador elegido, sin retirar", sorteo_c("ganador"))


LAMINAS = [("P-Ofertas-tipos-nuevos-1920", lista),
           ("P-Oferta-escalera-1920", escalera), ("P-Oferta-escalera-bajo-margen-1920", escalera_bajo),
           ("P-Oferta-categoria-1920", categoria), ("P-Oferta-monto-1920", monto),
           ("P-Sorteos-1920", sorteos), ("P-Sorteos-vacio-1920", sorteos_vacio),
           ("P-Sorteo-nuevo-1920", sorteo_nuevo), ("P-Sorteo-en-marcha-1920", sorteo_marcha), ("P-Sorteo-suspender-1920", sorteo_suspender),
           ("P-Sorteo-elegir-ganador-1920", sorteo_sortear), ("P-Sorteo-ganador-1920", sorteo_ganador),
           ("C-Venta-falta-para-descuento-1920", caja_falta), ("C-Venta-descuento-por-monto-1920", caja_monto),
           ("P-Cupon-sorteo-80mm", cupon_lamina), ("P-Cupon-sorteo-reimpresion-80mm", cupon_reimpresion), ("P-Cupon-sorteo-gratis-80mm", cupon_gratis),
           ("P-Cartel-categoria-80mm", cartel_categoria)]

if __name__ == "__main__":
    os.makedirs(os.path.join(AQUI, "project"), exist_ok=True)
    for nombre, fn in LAMINAS:
        html = fn(1920).replace("</title>", " · propuesta 2026-12-31, sin aprobar</title>", 1)
        open(os.path.join(AQUI, "project", f"{nombre}.dc.html"), "w", encoding="utf-8").write(html)
    print(len(LAMINAS), "láminas:", " ".join(n for n, _ in LAMINAS))
