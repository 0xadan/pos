"""Oferta que se apaga sola bajo el costo (RN-25, T-NUE-157): los estados que no tenían lámina, a 1920.

Base: P-Ofertas-tipos-nuevos-1920 (gen.py, el aviso rojo y el estado de fila ya aprobados), P-Oferta-1920,
P-Oferta-bajo-margen-1920 y P-Oferta-con-ventas-1920 (src/productos.py) e I-Hoy-1920 (src/informes.py).

Uso: python3 -B gen_apagada.py   (escribe solo sus nueve láminas en project/; no toca las 18 de gen.py)
Ver: make lienzo LIENZO=<esta carpeta> SALIDA=<carpeta temporal> PANTALLAS="…".

No hay piezas nuevas: Aviso, Estado, ErrorCampo y el renglón de Hoy. Los importes se calculan acá, en centavos.
"""
import os, sys
AQUI = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, AQUI)
from gen import *  # noqa: E402,F401  piezas del lienzo y de la propuesta
from informes import num, nums, renglon, barras, hbar  # noqa: E402

FIN = "se apagó sola y la caja cobra el precio normal."
SACALO = "Ya lo saqué"


# ------------------------------------------------------------------ textos
def motivo(m, costo, producto=None, junto=False, kilo=False):
    """La primera mitad del aviso. producto: solo en oferta de grupo de precio. junto: combo o cruzada."""
    de = " de todo junto" if junto else (" del kilo" if kilo else "") + (f" de {producto}" if producto else "")
    if m == "SUBIO_COSTO":
        return f"Subió el costo{de} a {pesos(costo)}"
    return f"Quedó por debajo del costo{de} ({pesos(costo)})"


def saca(titulo):
    return f"Sacá el cartel de {titulo}."


# titulo, tipo, fechas, precio, costo, vendido, motivo
OREO = ("Galletitas Oreo 118 g a $1.650", "Precio", "12/12 al 31/12", 165000, 170000, "22 u.", motivo("SUBIO_COSTO", 170000))
YOGUR = ("Yogur Ser 190 g a $900", "Precio", "15/12 al 05/01", 90000, 95000, "64 u.", motivo("SUBIO_COSTO", 95000, "Yogur Ser durazno 190 g"))
FERNET = ("Fernet + Coca", "Combo", "20/12 al 05/01", 1290000, 1330080, "12 u.", motivo("SUBIO_COSTO", 1330080, junto=True))
QUESO = ("Queso cremoso a $8.900 el kilo", "Precio", "18/12 al 28/12", 890000, 920000, "14,2 kg", motivo("SUBIO_COSTO", 920000, kilo=True))
FIDEOS = ("Llevando fideos, salsa más barata", "Venta cruzada", "10/12 al 10/01", 210000, 215000, "9 u.", motivo("BAJO_COSTO", 215000, junto=True))
ARROZ = ("Arroz Gallo Oro 1 kg a $1.900", "Precio", "01/12 al 31/12", 190000, 198000, "31 u.", motivo("BAJO_COSTO", 198000))
OTRAS = [("Coca-Cola 2,25 L a $3.500", "Precio", "Vigente", "ok", "15/12 al 31/12", "14,1 %", "46 u."),
         ("2 × Yerba Playadito 1 kg", "Por cantidad", "Vence en 2 días", "at", "01/12 al 24/12", "18 %", "31 u."),
         ("Llevando queso, salame más barato", "Venta cruzada", "Bajo tu margen", "err", "18/12 al 28/12", "7 %", "9 u."),
         ("Pan dulce a $6.900", "Precio", "Borrador", "info", "sin fechas", "25 %", "—"),
         ("3 × 2 en Jugo Tang", "Por cantidad", "Terminada", "off", "01/11 al 30/11", "22 %", "204 u.")]


def fila_ap(o):
    n, tp_, f, p, c, v, _ = o
    return (n, tp_, "Apagada sola: bajo el costo", "err", f, pct(p - c, c), v)


def aviso_ap(o, apagado=False, error=None):
    """El aviso aprobado. apagado: «Ya lo saqué» mientras se guarda. error: lo que contestó el intento, debajo del texto."""
    texto = f"{o[6]}: {FIN}"
    a = aviso("err", saca(o[0]), texto, SACALO)
    if apagado:
        a = a.replace(btn(SACALO, "sec", None, 30), btn(SACALO, "sec", None, 30, APAG))
    if error:
        cola = f'<span style="color: {INK2}">{texto}</span>'
        assert cola in a
        a = a.replace(cola, cola + f'<span style="display: block; margin-top: 2px">{err(error)}</span>')
    return a


# ------------------------------------------------------------------ Ofertas: la lista
def lista_ap(titulo, avisos, filas, tarjetas, texto_nota):
    cards = f'<div style="flex: none; display: flex; gap: 12px">{"".join(tarjetas)}</div>'
    t = tabla([("Oferta", None, "l"), ("Tipo", 120, "l"), ("Estado", 200, "l"), ("Fechas", 120, "l"), ("Ganás", 70, "r"), ("Vendido", 80, "r"), ("", 170, "r")],
              [[n, tp_, estado(e, k), f, g, v, ""] for n, tp_, e, k, f, g, v in filas], 0, 42, "Ofertas")
    p = panel(fila(buscar("Buscar una oferta"), filtros(["Todas", "Vigentes", "Borradores", "Terminadas"], 0), al="center", gap=12) + "".join(avisos) + t + anot(texto_nota), pad=12)
    return G(titulo, "Ofertas", "Ofertas", tabs(TO, 0, btn("Imprimir carteles de las vigentes", "sec", "printer", 34) + btn("Oferta nueva", "pri", "plus", 34)), cards + p, col=True)


GANASTE = tarjeta("$38.400", "Ganaste con ofertas este mes")
T_TRES = [tarjeta("2", "Vigentes"), tarjeta("1", "Vencen pronto", "en 2 días", "at"), tarjeta("1", "Bajo tu margen", "revisala", "err"), GANASTE]
TRES = [OREO, FERNET, ARROZ]


def ofertas_textos(_):
    cinco = [OREO, YOGUR, FERNET, QUESO, FIDEOS]
    return lista_ap("Varias apagadas · los textos del aviso", [aviso_ap(o) for o in cinco], [fila_ap(o) for o in cinco] + OTRAS[:1],
                    [tarjeta("1", "Vigentes"), tarjeta("0", "Vencen pronto"), tarjeta("0", "Bajo tu margen"), GANASTE],
                    "Un aviso por oferta apagada; acá no se agrupan ni salen las terminadas, que siguen en Hoy. De arriba abajo: un producto · grupo de precio, que nombra al que quedó bajo el costo · "
                    "combo · por kilo · venta cruzada que no se apagó por una suba («Quedó por debajo del costo…»). En combo y cruzada el importe es el costo de todo junto. "
                    "La apagada no cuenta en las tres primeras tarjetas y, elegida, no lleva «Cartel» ni «WhatsApp».")


def ofertas_marcando(_):
    return lista_ap("«Ya lo saqué» en curso", [aviso_ap(o, apagado=True) for o in TRES], [fila_ap(o) for o in TRES] + OTRAS, T_TRES,
                    "Mientras se guarda, los botones «Ya lo saqué» quedan apagados y no cambia el texto, igual que en Hoy. Al terminar se va ese aviso y el foco pasa al botón del que sigue; "
                    "la oferta queda «Apagada sola: bajo el costo» hasta que se guarde corregida.")


def ofertas_error(_):
    return lista_ap("No se pudo marcar", [aviso_ap(o, error="Algo falló. Probá de nuevo." if o is FERNET else None) for o in TRES], [fila_ap(o) for o in TRES] + OTRAS, T_TRES,
                    "El error va dentro del aviso que falló, con el texto que devuelve el intento (sin internet, el de siempre), y se borra al probar de nuevo. "
                    "El aviso no se va, los botones se vuelven a prender y el foco queda en el de ese aviso.")


# ------------------------------------------------------------------ Hoy
def hoy_ap(titulo, carteles, texto_nota):
    base = [renglon("err", "1 factura rechazada por ARCA.", "Venta 1.281 · $15.300.", "Ir a Facturas"), renglon("err", "2 cobros de Mercado Pago para revisar.", "$12.500 y $4.300, sin venta.", "Ir a Cobros"),
            renglon("err", "1 pago vencido.", "Distribuidora Sur · $48.000.", "Ir a Pagos")]
    resolver = panel("".join(base + carteles) + f'<div style="padding-top: 10px">{anot(texto_nota)}</div>', title=f"Hay que resolver · {len(base) + len(carteles)}", flex="none", gap=0)
    cuenta = panel(renglon("at", "El Molino va por el 92 % del tope anual.", "Conviene cobrar con otra cuenta.", "Ir a Facturación") + renglon("at", "18 productos para reponer.", "6 son de Distribuidora Sur.", "Ir a Reposición")
                   + renglon("at", "3 clientes con la deuda vencida.", "Avisales por WhatsApp.", "Ir a Deudores"), title="Para tener en cuenta · 3", gap=0)
    mas = panel(hbar([("Pan francés", 62, "$48.300"), ("Coca-Cola 2,25 L", 55, "$43.450"), ("Jamón cocido Paladini", 49, "$38.740"), ("Queso cremoso", 40, "$31.360"), ("Yerba Playadito 1 kg", 33, "$27.900"), ("Tomate redondo", 25, "$19.200"),
                      ("Leche La Serenísima 1 L", 22, "$16.650"), ("Facturas", 18, "$14.100")]), title="Lo más vendido hoy")
    pagos = panel(tabla([("Vence", 122, "l"), ("A quién", None, "l"), ("Importe", 92, "r")], [[estado("Vencido 15/12", "err"), "Distribuidora Sur", "$48.000"], [estado("Hoy", "at"), "Alquiler del local", "$35.000"],
                                                                                       ["29/12", "Distribuidora Sur", "$237.097,20"], ["30/12", "Frigorífico Paladini", "$212.900"]], None, 34, "Pagos")
                  + fila(btn("Ver la agenda", "sec", None, 30)), title="Pagos de esta semana", flex="none")
    sem = panel(barras([612, 655, 702, 688, 735, 0, 0], ["Jue", "Vie", "Sáb", "Lun", "Hoy", "Mié", "Jue"], 150, 4, lambda v: f"${v} mil" if v else "—") + nota("Los últimos días abiertos. El domingo no abrís."), title="Cómo viene la semana", flex="none")
    top = nums(num("$735.050", "Vendido hoy · 75 ventas", "+6,8 % que el martes pasado"), num("≈&nbsp;$198.400", "Ganancia de hoy", "estimada", "at"), num("$391.450", "Cobrado sin efectivo", "31 cobros · 53 %", "info"),
               num("$267.500", "Efectivo en el cajón", "", "ok", btn("Ver el turno", "sec", None, 30)))
    reponer = panel(tabla([("Producto", None, "l"), ("Quedan", 70, "r")], [["Fanta 1,5 L", estado("5 u.", "err")], ["Schweppes tónica 1,5 L", estado("3 u.", "err")], ["Leche La Serenísima 1 L", "8 u."], ["Yerba Playadito 1 kg", "6 u."],
                                                                         ["Queso cremoso", "2,1 kg"]], None, 34, "Para reponer") + fila(btn("Ver los 18 para reponer", "sec", None, 30)), title="Para reponer")
    c = (f'{top}<div style="flex: 1; min-height: 0; display: flex; gap: 12px"><div style="flex: 1.15; min-width: 0; display: flex; flex-direction: column; gap: 12px">{resolver}{cuenta}</div>'
         f'<div style="flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 12px">{sem}{mas}</div><div style="flex: none; width: 380px; display: flex; flex-direction: column; gap: 12px">{pagos}{reponer}</div></div>')
    return G(titulo, "Hoy", "Hoy", f'{SP}<span style="font-size: 13px; color: {INK2}">Martes 22 de diciembre · actualizado 20:05</span>{btn("Actualizar", "sec", None, 34)}', c, col=True)


def renglon_ap(o):
    return renglon("err", saca(o[0]), f"{o[6]}: {FIN}", SACALO)


def hoy_apagada(_):
    return hoy_ap("Una oferta apagada", [renglon_ap(OREO), renglon("err", saca("Sidra Real 720 ml a $2.100"), "Terminó ayer. La caja ya cobra el precio normal.", SACALO)],
                  "El renglón de la apagada es el de cartel de siempre, con el motivo en el segundo renglón; sale aunque no se haya impreso cartel. "
                  "Los de cartel van al final: primero las apagadas, después las terminadas. Mientras se guarda y si falla, como hoy.")


def hoy_mezcla(_):
    juntas = renglon("err", "Sacá los carteles de 4 ofertas.", "Sidra Real 720 ml a $2.100, Turrón Arcor 25 g a $450, Budín Bimbo a $2.300 y 3 × 2 en Jugo Tang.", "Ya los saqué")
    return hoy_ap("Apagadas y terminadas", [renglon_ap(OREO), renglon_ap(FERNET), juntas],
                  "Las apagadas van siempre una por una, cada una con su motivo. El renglón que junta más de tres es solo de las terminadas, y «Ya los saqué» marca solo esas.")


# ------------------------------------------------------------------ la ficha
TITULO_AP = "Se apagó sola: la caja cobra el precio normal."
VUELVE = "Vuelve cuando la guardes."
ACEITE_P, ACEITE_C = 360000, 305000     # precio normal y costo de hoy (antes $2.600)
OREO_P = 199000


def num_(c):
    """El importe de un campo: sin el signo de pesos."""
    return pesos(c).replace("$", "")


def porc(parte, total):
    return pct(parte, total).replace(" %", "")


def ficha_ap(titulo, nombre, producto, normal, costo, precio, fechas, caso, conviene, fue):
    """caso: abierta | corregida | ventas | ventas_pin."""
    ventas = caso.startswith("ventas")
    ro = f"background: {BG}; border: 1px solid {LINE}; border-radius: 6px; padding: 8px 10px" if ventas else ""
    cand = f'<div style="display: flex; align-items: center; gap: 6px; font-size: 12.5px; font-weight: 700; color: {INK2}">{icon("lock", 14)}Solo lectura: ya tuvo ventas</div>' if ventas else ""
    pin = ""
    if caso == "abierta":
        pin = aviso("err", "Queda por debajo de tu margen mínimo (10 %).", "Se puede activar igual con el PIN del Dueño.") + pin_row("Activar una oferta bajo el margen mínimo queda registrado.")
    if caso == "ventas_pin":
        pin = aviso("err", f"El precio queda por debajo del costo ({pesos(costo)}).", "Se puede activar igual con el PIN del Dueño.") + pin_row("Activar una oferta bajo el costo queda registrado.")
    izq = panel(aviso("err", TITULO_AP, f"{motivo('SUBIO_COSTO', ACEITE_C if not ventas else 170000)}. {VUELVE}")
                + fila(field("Título", nombre.replace("$2.900", "$3.400") if caso == "corregida" else nombre, fid="ot")) + f'<div style="{ro}; display: flex; flex-direction: column; gap: 10px">{cand}{tipo(0)}'
                + sec("Productos") + fila(buscar("Escaneá o buscá un producto para sumarlo"), al="center")
                + tabla([("Producto", None, "l"), ("Precio normal", 110, "r"), ("Costo", 90, "r"), ("", 70, "r")], [[producto, pesos(normal), pesos(costo), btn("Sacar", "sec", None, 28)]], None, 40, "Productos de la oferta")
                + sec("Precio de la oferta") + fila(field("Precio en oferta", num_(precio), suffix="$", fid="op"), f'<span title="Cambiar uno cambia el otro" style="height: 34px; display: flex; align-items: center; color: {INK2}">{icon("transfer", 16)}</span>',
                                                    field("Margen que queda", porc(precio - costo, costo), suffix="%", fid="om"), field("Margen mínimo", "10", suffix="%", fid="oi")) + '</div>'
                + pin + sec("Cuándo") + fila(field("Desde", fechas[0], fid="od"), field("Hasta", fechas[1], fid="oh"), sel("Días", "Todos los días")) + pie_terminar(),
                flex="1.25", title=nombre, right=estado("Apagada sola: bajo el costo", "err") + (SUCIO if caso == "corregida" else "") + btn("Guardar", "pri", "check", 32))
    return ficha(titulo, izq + derecha(panel(conviene, title="¿Conviene?", flex="none"), panel(fue, title="Cómo le fue")))


def pierde(c):
    return bigw(f"{pesos(c)} por unidad", "Ganás con la oferta"), aviso("err", "No conviene.", f"Con este precio perdés {pesos(-c)} por unidad.")


def aceite(caso, precio, texto_nota):
    sin = ACEITE_P - ACEITE_C
    if precio < ACEITE_C:
        g, a = pierde(precio - ACEITE_C)
        conviene = g + kv([("Ganás sin la oferta", f"{pesos(sin)} por unidad"), ("Venías vendiendo", "2,5 u. por día")]) + a
    else:
        conviene = (bigw(f"{pesos(precio - ACEITE_C)} por unidad", "Ganás con la oferta") + kv([("Ganás sin la oferta", f"{pesos(sin)} por unidad"), ("Para ganar lo mismo tenés que vender", "1,6 veces más"), ("Venías vendiendo", "2,5 u. por día")])
                    + aviso("at", "Hoy no conviene: vendés 2,5 por día y necesitás 4.", ""))
    return ficha_ap("Apagada sin ventas" + (" · corregida" if caso == "corregida" else ""), "Aceite Natura 900 ml a $2.900", "Aceite Natura 900 ml", ACEITE_P, ACEITE_C, precio, ("02/01/2027", "15/01/2027"), caso,
                    conviene, nota("Todavía no tuvo ventas.") + anot(texto_nota))


def oferta_apagada(_):
    return aceite("abierta", 290000, "Recién abierta. El aviso de arriba es lo único nuevo: el resto es la ficha de siempre, que con este precio pide el PIN como cualquier oferta bajo el margen mínimo. "
                  "«Ya lo saqué» no está en la ficha: va en Ofertas y en Hoy. Apagada no lleva «Hacer el cartel» ni «Publicar en WhatsApp».")


def oferta_corregida(_):
    return aceite("corregida", 340000, "Con el precio corregido se va el pedido de PIN. Al guardar vuelve a la caja y a su estado de siempre, y se van este aviso y el de la lista. "
                  "Si al guardar el costo subió otra vez, se queda apagada con el motivo nuevo.")


def oreo(caso, costo, texto_nota):
    sin = OREO_P - costo
    if costo > 165000:
        g, a = pierde(165000 - costo)
        conviene = g + kv([("Ganás sin la oferta", f"{pesos(sin)} por unidad"), ("Venías vendiendo", "1,8 u. por día")]) + a
    else:
        conviene = (bigw(f"{pesos(165000 - costo)} por unidad", "Ganás con la oferta") + kv([("Ganás sin la oferta", f"{pesos(sin)} por unidad"), ("Para ganar lo mismo tenés que vender", "3,3 veces más"), ("Venías vendiendo", "1,8 u. por día")])
                    + aviso("err", "No conviene.", "Tendrías que vender 6 por día."))
    fue = kv([("Vendidas en 10 días", "22 u. · 2,2 por día"), ("Antes de la oferta", "1,8 por día"), ("Ganaste con la oferta", pesos(22 * (165000 - 138000))), ("Habrías ganado sin ella", pesos(18 * (OREO_P - 138000)), AMB)])
    return ficha_ap("Apagada con ventas" + (" · sigue bajo el costo" if caso == "ventas_pin" else ""), OREO[0], "Galletitas Oreo 118 g", OREO_P, costo, 165000, ("12/12/2026", "31/12/2026"), caso, conviene, fue + anot(texto_nota))


def oferta_ventas(_):
    return oreo("ventas", 150000, "El costo volvió a bajar a $1.500 y la oferta sigue apagada: no vuelve sola. En esta ficha «Guardar» anda aunque no haya cambios y no pide PIN, tampoco si queda entre el costo y el margen mínimo. El aviso rojo va en lugar del azul «Esta oferta ya tuvo ventas.» "
                "El aviso cuenta por qué se apagó, con el costo de ese momento.")


def oferta_ventas_pin(_):
    return oreo("ventas_pin", 170000, "Sigue bajo el costo y el precio ya no se puede cambiar: «Guardar» pide el PIN del Dueño, en la ficha, como el de bajo margen. "
                "La otra salida es «Terminar la oferta».")


LAMINAS = [("I-Hoy-oferta-apagada-1920", hoy_apagada), ("I-Hoy-apagadas-y-terminadas-1920", hoy_mezcla),
           ("P-Oferta-apagada-1920", oferta_apagada), ("P-Oferta-apagada-corregida-1920", oferta_corregida),
           ("P-Oferta-apagada-con-ventas-1920", oferta_ventas), ("P-Oferta-apagada-con-ventas-pin-1920", oferta_ventas_pin),
           ("P-Ofertas-apagadas-textos-1920", ofertas_textos), ("P-Ofertas-apagadas-marcando-1920", ofertas_marcando), ("P-Ofertas-apagadas-error-1920", ofertas_error)]

if __name__ == "__main__":
    for nombre, fn in LAMINAS:
        html = fn(1920).replace("</title>", " · oferta apagada, estados que faltaban · 2026-12-31</title>", 1)
        open(os.path.join(AQUI, "project", f"{nombre}.dc.html"), "w", encoding="utf-8").write(html)
    print(len(LAMINAS), "láminas:", " ".join(n for n, _ in LAMINAS))
