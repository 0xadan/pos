"""Sorteo con cupones (RF-100, RN-32, T-NUE-161): los estados que no tenían lámina, a 1920 y en papel.

Base, sin tocar (gen.py): P-Sorteos-1920, P-Sorteos-vacio-1920, P-Sorteo-{nuevo,en-marcha,elegir-ganador,ganador,suspender}-1920
y P-Cupon-sorteo-{80mm,gratis-80mm,reimpresion-80mm}.
Piezas: las de esas láminas, el candado y el error de campo de la oferta por categoría (gen_categoria.py) y el PIN fallado
de la escalera (gen_escalera.py).

Uso: python3 -B gen_sorteo.py [Nombre…]   (escribe solo sus láminas en project/; no toca las de los otros generadores)
Ver: make lienzo LIENZO=<esta carpeta> SALIDA=<carpeta temporal> PANTALLAS="…".

No hay piezas nuevas. El Cajero ve «Ofertas» en el menú y una sola pestaña, «Sorteos», sin plata ni botones del Dueño.
Elegir el ganador pide siempre el PIN del Dueño (decisión 66); en las demás ventanas el campo no se ve con el Dueño ya verificado (ADR 0133).
No hay nombre ni teléfono de ningún participante: el ganador es un número y su ticket.
"""
import os, sys
AQUI = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, AQUI)
from gen import *  # noqa: E402,F401  piezas del lienzo y de la propuesta
from gen_escalera import pin_esc  # noqa: E402
from gen_categoria import con_error  # noqa: E402
from a import rail, header  # noqa: E402
from caja import modal, pin_row, err  # noqa: E402

APROBADAS = ("P-Sorteos-1920", "P-Sorteos-vacio-1920", "P-Sorteo-nuevo-1920", "P-Sorteo-en-marcha-1920", "P-Sorteo-elegir-ganador-1920",
             "P-Sorteo-ganador-1920", "P-Sorteo-suspender-1920", "P-Cupon-sorteo-80mm", "P-Cupon-sorteo-gratis-80mm", "P-Cupon-sorteo-reimpresion-80mm")
NOMBRE = "Canasta de Reyes"
ENLACE = "https://chat.whatsapp.com/Ejemplo0192ElMolino"
E_PIN = "Ese PIN no es el del Dueño. Te quedan 3 intentos."
E_OTRO = "Ya hay un sorteo en marcha: Canasta de Reyes."
E_ENLACE = "El enlace tiene que empezar con https://chat.whatsapp.com/ o https://whatsapp.com/channel/."
E_FECHA = "El sorteo va después del último día de compras."
E_COSTO = "Ese producto no tiene costo cargado."
E_MONTO = "Poné un monto mayor que cero."
SIN_NUMEROS = "Todavía no se entregó ningún número."
SIN_MARGEN = "Todavía no se puede calcular."
COLE = [("Leche chocolatada Cindor 1 L", 2, 240000), ("Galletitas Oreo 118 g", 2, 170000), ("Jugo Tang naranja 18 g", 5, 25000)]
assert sum(q * c for _, q, c in COLE) == 945000     # el «$9.450» de la lista aprobada


# ------------------------------------------------------------------ piezas
def parrafo(t):
    return f'<p style="margin: 0; font-size: 13.5px">{t}</p>'


def con_nota(m, texto, ancho=480):
    """La ventana con su nota debajo, como en P-Sorteo-suspender-1920."""
    return (f'<div style="display: flex; flex-direction: column; gap: 10px; width: {ancho}px">{m}'
            f'<div style="background: #fff; border-radius: 6px; padding: 8px 10px">{anot(texto)}</div></div>')


def pie2(frase, boton_html):
    """El pie de la ficha (gen.pie) con otro botón."""
    return SP + f'<div style="flex: none; display: flex; align-items: center; gap: 10px; border-top: 1px solid {LINE}; padding-top: 8px"><span style="flex: 1; min-width: 0; font-size: 12.5px; color: {INK2}">{frase}</span>{boton_html}</div>'


PIE_SUSPENDER = pie("Suspenderlo deja de entregar números. Se puede reanudar.", "Suspender el sorteo")
EDITAR = btn("Editar", "sec", None, 32)


def costo(c=PREMIO_COSTO, margen=True):
    """«¿Cuánto te cuesta?» de las aprobadas; sin margen, la frase del servidor en el lugar de la cuenta."""
    if margen:
        de_mas = -(-c * 10000 // NETA_PB // 100) * 100
        filas = [("De cada $100 que vendiste este mes te quedaron, ya sin comisiones", pesos(NETA_PB)), ("Se paga con", f"{pesos(de_mas)} de ventas de más")]
    else:
        filas = [("Se paga con", f'<span style="font-weight: 500; color: {INK2}">{SIN_MARGEN}</span>')]
    return panel(bigw(pesos(c), "El premio te cuesta") + kv(filas), title="¿Cuánto te cuesta?", flex="none")


def cupon2(numeros=("0212", "0213", "0214"), origen="Ticket 004871 · 02/01/2027 12:14", nombre="CANASTA DE REYES", premio=PREMIO,
           sortea="miércoles 06/01/2027", retira="13/01/2027", qr=True):
    """El cupón aprobado (gen.cupon), con el premio, las fechas y el QR por parámetro."""
    pr = "".join(f'<div>{q} {n}</div>' for n, q, _ in premio)
    nums = "".join(f'<span style="font-size: 64px; font-weight: 900; letter-spacing: -0.05em; line-height: 1.1">{x}</span>' for x in numeros)
    grupo = (f'<div style="display: flex; justify-content: center">{qr_muestra()}</div>'
             f'<div style="font-size: 26px; font-weight: 700; margin-top: 10px">Entrá al grupo de WhatsApp:<br>ofertas y el número ganador</div>{RAYA}') if qr else ""
    return (f'<div style="{PAPEL}">'
            f'<div style="font-size: 26px; font-weight: 800">EL MOLINO</div>'
            f'<div style="font-size: 44px; font-weight: 900; letter-spacing: -0.02em; line-height: 1.1; margin-top: 6px; text-wrap: balance">{nombre}</div>'
            f'<div style="font-size: 26px; font-weight: 700; margin-top: 6px">Se sortea el {sortea}</div>{RAYA}'
            f'<div style="font-size: 22px; font-weight: 800">PREMIO</div><div style="font-size: 26px; font-weight: 500">{pr}</div>{RAYA}'
            f'<div style="font-size: 22px; font-weight: 800">{"TUS NÚMEROS" if len(numeros) > 1 else "TU NÚMERO"}</div>'
            f'<div style="display: flex; flex-wrap: wrap; justify-content: center; gap: 0 32px">{nums}</div>'
            f'<div style="font-size: 22px; font-weight: 600; margin-top: 4px">{origen}</div>{RAYA}{grupo}'
            f'<div style="font-size: 26px; font-weight: 500">El premio se retira hasta el {retira}<br>con este cupón.</div>'
            f'<div style="font-size: 26px; font-weight: 900; margin-top: 12px">SIN OBLIGACIÓN DE COMPRA</div></div>')


assert cupon2() == cupon()     # el de las aprobadas, sin cambios


# ------------------------------------------------------------------ el detalle
def sin_plata(filas):
    """Lo que ve el Cajero: sin el total ni los importes de lo fiado y lo devuelto."""
    out = []
    for cuando, ticket, _, numeros, acl, k, b in filas:
        if acl.startswith("Fiado"):
            acl, k = "", ""
        elif acl.startswith("Devolvió"):
            acl = acl.split(": ", 1)[1].capitalize()
        out.append((cuando, ticket, None, numeros, acl, k, b))
    return out


def tabla_cupones(filas, cajero=False, vacia=None):
    def acl(t, k, b):
        e = "" if not t else (estado(t, k) if k else gris(t))
        return f'<span style="display: flex; align-items: center; gap: 10px">{e}{btn(b, "sec", None, 28) if b else ""}</span>'
    cols = [("Cuándo", 96, "l"), ("Ticket", 96, "l"), ("Total", 90, "r"), ("Números", 160, "l"), ("", None, "l")]
    rows = [[a, b, c, f"<b>{d}</b>", acl(t, k, bt)] for a, b, c, d, t, k, bt in filas]
    if cajero:
        cols = cols[:2] + cols[3:]
        rows = [r[:2] + r[3:] for r in rows]
    t = tabla(cols, rows, None, 38, "Ventas y cupones")
    if vacia:
        assert t.endswith("</div>")
        t = t[:-len("</div>")] + f'<div role="row" style="display: flex; height: 38px; align-items: center; padding: 0 12px; color: {INK2}">{vacia}</div></div>'
    return t


def tarjetas(en_juego="211", anulados="3", ventas="91", gratis="6"):
    return f'<div style="flex: none; display: flex; gap: 12px">{tarjeta(en_juego, "Números en juego")}{tarjeta(anulados, "Anulados")}{tarjeta(ventas, "Ventas que participaron")}{tarjeta(gratis, "Cupones gratis")}</div>'


def detalle(st, gan, acc="", filas=VENTAS, cards=None, pie_html="", costo_html=None, cajero=False, vacia=None, tabla_html=None):
    """El detalle de las aprobadas (gen.sorteo_c) por partes: estado, botones del encabezado, lista, pie y panel «Ganador»."""
    t = tabla_html or tabla_cupones(sin_plata(filas) if cajero else filas, cajero, vacia)
    izq = panel(fila(buscar("Buscar por número o por ticket"), al="center") + t + pie_html, flex="1.25", title=NOMBRE, right=st + acc)
    der = derecha(gan) if cajero else derecha(costo_html or costo(), gan)
    return (f'<div style="flex: 1; min-width: 0; min-height: 0; display: flex; flex-direction: column; gap: 12px">{cards or tarjetas()}'
            f'<div style="flex: 1; min-height: 0; display: flex; gap: 12px">{izq}{der}</div></div>')


assert costo() == costo_panel()     # el de las aprobadas, sin cambios
assert sorteo_c("marcha").startswith(detalle(estado("En marcha"), "@@", gris("Hoy 2 de 10") + btn("Imprimir un cupón gratis", "sec", "printer", 32), pie_html=PIE_SUSPENDER).split("@@")[0])


FECHAS = [("Compras hasta", "05/01/2027"), ("Se sortea el", "06/01/2027"), ("Se retira hasta el", "13/01/2027")]


def por_sortear(frase, texto_nota="", filas=FECHAS, apagado=True):
    return panel(kv(filas) + fila(btn("Elegir el ganador", "pri", None, 36, APAG if apagado else ""), gris(frase), al="center")
                 + (anot(texto_nota) if texto_nota else ""), title="Ganador")


T_0147 = ("Ticket", "004655 · 30/12 11:20 · $42.300")
E_0147 = ("Elegido", "06/01 10:05 · Carlos")
RETIRAR = "Marcar el premio como retirado"
OTRO = "Elegir otro ganador"


def sorteado(numero, filas, estado_html, botones, texto_nota="", anteriores=None):
    ant = ""
    if anteriores:
        ant = sec("Ganadores anteriores") + tabla([("Número", 70, "l"), ("Ticket", None, "l"), ("Elegido", 90, "l"), ("", 130, "l")], anteriores, None, 36, "Ganadores anteriores")
    return panel(bigw(numero, "Número ganador") + kv(filas) + estado_html + (fila(*botones, al="center") if botones else "") + ant
                 + (anot(texto_nota) if texto_nota else ""), title="Ganador")


SIN_RETIRAR = estado("Sorteado · sin retirar", "t")


def vencido_c(texto_nota=""):
    """14/01: pasó el plazo y nadie lo retiró."""
    g = sorteado("0147", [T_0147, E_0147, ("Se retiraba hasta el", "13/01/2027")],
                 aviso("at", "El plazo venció el 13/01.", "Todavía se lo podés entregar."),
                 [btn(RETIRAR, "pri", "check"), btn(OTRO, "sec")], texto_nota)
    return detalle(SIN_RETIRAR, g)


def suspendido_c(texto_nota=""):
    """03/01: suspendido, todavía dentro de los días de compra."""
    g = por_sortear("Suspendido: no se sortea", texto_nota)
    return detalle(estado("Suspendido", "off") + EDITAR, g,
                   pie_html=pie2("<b>Suspendido el 03/01.</b> Se rompió la heladera: no llego con el premio", btn("Reanudar el sorteo", "sec", None, 32)))


# ------------------------------------------------------------------ 1 · el Cajero
def marco_cajero(titulo, content, modal_html=None):
    """El marco de gestión con el menú del Cajero más «Ofertas», y una sola pestaña."""
    def enlace(n, on):
        st = f"background: {YEL}; color: {NAVY2}; font-weight: 700" if on else "color: #D7E0EE; font-weight: 500"
        return f'<a href="#" style="display: flex; align-items: center; height: 32px; padding: 0 12px; border-radius: 5px; text-decoration: none; font-size: 13.5px; {st}">{n}</a>'
    r = rail("Etiquetas", W, False)
    assert enlace("Etiquetas", True) in r
    r = r.replace(enlace("Etiquetas", True), enlace("Ofertas", True) + enlace("Etiquetas", False), 1)
    tapa = f'<div style="position: absolute; inset: 0; background: rgba(20, 32, 46, .55); display: flex; align-items: center; justify-content: center; gap: 24px">{modal_html}</div>' if modal_html else ""
    body = (f'{r}<div style="flex: 1; min-width: 0; display: flex; flex-direction: column; position: relative">{header("Ofertas", tabs(["Sorteos"], 0))}'
            f'<div style="flex: 1; min-height: 0; display: flex; gap: 12px; padding: 12px">{content}</div>{tapa}</div>')
    return page(f"Ofertas · Sorteos · {titulo} · 1920", W, body, BG, INK, h=H, zoom=Z)


def el_sorteo(texto_nota):
    premio = tabla([("Producto", None, "l"), ("Cantidad", 80, "r")], [[n, f"<b>{q}</b>"] for n, q, _ in PREMIO], None, 34, "Premio")
    return panel(sec("Premio") + premio + sec("Cuándo") + kv(FECHAS) + sec("Números") + kv([("Un número cada", "$10.000"), ("Tope por compra", "5 números")])
                 + anot(texto_nota), title="El sorteo")


def cajero_c(hoy="Hoy 2 de 10"):
    return detalle(estado("En marcha"), el_sorteo(
        "El Cajero entra por «Ofertas» y ve solo el sorteo en marcha: sin «Sorteo nuevo», «Suspender», «Elegir el ganador» ni «¿Cuánto te cuesta?». "
        "La lista no lleva la columna «Total» ni los importes de lo fiado y lo devuelto: «Devolvió $10.000: 1 anulado» pasa a «1 anulado». "
        "«Reimprimir» no pide PIN antes del sorteo. Pasado el último día de compras ya no ve el sorteo."),
        gris(hoy) + btn("Imprimir un cupón gratis", "sec", "printer", 32), cajero=True)


def cajero(_):
    return marco_cajero("Vista del Cajero", cajero_c())


def cajero_vacio(_):
    p = panel(vacio("tag", "No hay un sorteo en marcha.", ""), pad=12)
    return marco_cajero("Vista del Cajero · sin sorteo", p)


def cajero_pin(_):
    m = modal("Imprimir un cupón gratis", pin_row("Hoy ya salieron 10 cupones gratis: ingresá el PIN del Dueño."),
              SP + btn("Volver", "sec") + btn("Imprimir el cupón", "pri", "printer"), 480)
    m = con_nota(m, f"Sale al tocar «Imprimir un cupón gratis» con el tope del día cumplido («Hoy 10 de 10»); antes del tope el cupón sale sin preguntar. PIN equivocado, debajo del campo: «{E_PIN}» "
                    "Al Dueño ya verificado no se le pide. Si el sorteo dejó de estar en marcha: «El sorteo no está en marcha.»")
    return marco_cajero("Cupón gratis pasado el tope", cajero_c("Hoy 10 de 10"), m)


# ------------------------------------------------------------------ 2 · el detalle del Dueño
def programado(_):
    g = por_sortear("Se elige desde el 06/01",
                    "Activo antes del primer día de compras: «Programado», con el reloj. No hay «Imprimir un cupón gratis» hasta que esté en marcha. "
                    f"La lista vacía dice «{SIN_NUMEROS}», también en marcha. «Editar» abre el formulario; se ve mientras no haya ganador. "
                    "El día del sorteo, sin ningún número válido: «Listo para sortear», el botón sigue apagado y al lado dice «No hay números para sortear.»",
                    [("Compras desde", "26/12/2026")] + FECHAS)
    return sorteo_marco("Sorteo programado", detalle(estado("Programado", "t") + EDITAR, g, filas=[], cards=tarjetas("0", "0", "0", "0"), pie_html=PIE_SUSPENDER, vacia=SIN_NUMEROS))


def suspendido(_):
    return sorteo_marco("Sorteo suspendido", suspendido_c(
        "El motivo se lee en el pie, con el día. Suspendido no entrega números ni cupones gratis; «Reimprimir» sigue andando. "
        "Pasado el último día de compras, «Reanudar el sorteo» queda apagado y al lado dice «Se podía reanudar hasta el 05/01»: ese sorteo ya no se sortea."))


def reanudar(_):
    m = modal("Reanudar «Canasta de Reyes»", parrafo("Vuelve a entregar números <b>hasta el 05/01</b>. Las ventas de estos días no suman.") + pin_row(),
              SP + btn("Volver", "sec") + btn("Reanudar el sorteo", "pri"), 480)
    m = con_nota(m, f"PIN equivocado: «{E_PIN}» Con el Dueño ya verificado no se ve el campo de PIN. Si mientras tanto se activó otro, debajo del texto y en rojo: «{E_OTRO}»")
    return sorteo_marco("Reanudar el sorteo", suspendido_c(), m)


def retirar(_):
    m = modal(RETIRAR, kv([("Número ganador", "0147"), T_0147])
              + parrafo("Mirá que el cupón tenga ese número. Los 4 productos del premio salen del stock y <b>no se puede deshacer</b>."),
              SP + btn("Volver", "sec") + btn("Marcar como retirado", "pri", "check"), 480)
    m = con_nota(m, "No pide PIN; queda registrado. Si una devolución anuló el número mientras tanto: «Ese número quedó anulado: elegí otro ganador.» Si ya estaba retirado: «El premio ya se retiró.»")
    return sorteo_marco("Marcar el premio como retirado", sorteo_c("ganador"), m)


def retirado(_):
    g = sorteado("0147", [T_0147, E_0147, ("Lo entregó", "Carlos")],
                 aviso("ok", "Retirado el 08/01 16:20.", "Los 4 productos salieron del stock."), None,
                 "Es el final del sorteo: no quedan botones en «Ganador» ni «Editar». Una devolución posterior anula los números en la lista, pero el retiro no se revierte. "
                 "En la lista de sorteos: «Premio retirado» y el número en «Ganador».")
    return sorteo_marco("Premio retirado", detalle(estado("Premio retirado"), g))


def plazo_vencido(_):
    return sorteo_marco("Plazo de retiro vencido", vencido_c(
        "Desde el día siguiente al plazo (14/01) se prende «Elegir otro ganador». El premio se puede entregar igual mientras no se elija otro. El botón principal sigue siendo uno solo."))


def ganador_anulado(_):
    g = sorteado("<s>0147</s>", [T_0147, E_0147, ("Anulado", "09/01 17:40 · devolución")],
                 aviso("err", "El 0147 quedó anulado por una devolución.", "Elegí otro ganador."),
                 [btn(RETIRAR, "sec", "check", 36, APAG), btn(OTRO, "pri")],
                 "El número va tachado, como en la lista. «Elegir otro ganador» se prende en el momento, sin esperar el plazo, y pasa a ser el botón principal. Si ya no queda ningún número válido, queda apagado y dice «No hay números para sortear.»")
    return sorteo_marco("Ganador anulado por una devolución", detalle(SIN_RETIRAR, g, cards=tarjetas("210", "4")))


def elegir_otro(_):
    cuerpo = (kv([("Números entregados", "214"), ("De cupones gratis", "6"), ("Anulados", "3"), ("Ya ganó y no lo retiró", "0147"), ("Entran al sorteo", "210")], True)
              + parrafo("El nuevo ganador tiene hasta el 21/01 para retirar. Queda guardado y <b>no se puede volver a sortear</b>.") + pin_row())
    m = modal("Elegir otro ganador de «Canasta de Reyes»", cuerpo, SP + btn("Volver", "sec") + btn(OTRO, "pri", "check"), 480)
    m = con_nota(m, f"Pide siempre el PIN del Dueño, aunque ya esté verificado. El plazo corre desde el día en que se elige. PIN equivocado: «{E_PIN}»")
    return sorteo_marco("Elegir otro ganador", vencido_c(), m)


def otro_ganador(_):
    g = sorteado("0031", [("Ticket", "004512 · 27/12 18:02 · $21.900"), ("Elegido", "14/01 09:12 · Carlos"), ("Se retira hasta el", "21/01/2027")],
                 espera("Todavía no lo retiraron.", "Quedan 7 días."),
                 [btn(RETIRAR, "pri", "check"), btn(OTRO, "sec", None, 36, APAG), gris("Desde el 22/01")],
                 "Los anteriores quedan a la vista, del último al primero, con lo que pasó: «No lo retiró» o «Anulado». No se pueden volver a elegir.",
                 [["<b>0147</b>", "004655 · 30/12 11:20", "06/01 10:05", gris("No lo retiró")]])
    return sorteo_marco("Otro ganador, con el anterior a la vista", detalle(SIN_RETIRAR, g))


def pin_incorrecto(_):
    cuerpo = (kv([("Números entregados", "214"), ("De cupones gratis", "6"), ("Anulados", "3"), ("Entran al sorteo", "211")], True)
              + parrafo("El ganador queda guardado y <b>no se puede volver a sortear</b>.") + pin_esc("Pide el PIN del Dueño y queda registrado.", E_PIN))
    m = modal("Elegir el ganador de «Canasta de Reyes»", cuerpo, SP + btn("Volver", "sec") + btn("Elegir el ganador", "pri", "check"), 480)
    m = con_nota(m, "Igual en todas las ventanas del sorteo que piden PIN: el error va debajo del campo, que queda vacío y con el foco, y se va al escribir. No se eligió nada. "
                    "Bloqueado, la frase del servidor: «Demasiados intentos. Probá de nuevo en 5 min.» Si otra pantalla ya lo eligió: «Ya hay un ganador: el 0147.» y se cierra.")
    return sorteo_marco("Elegir el ganador · PIN incorrecto", sorteo_c("sortear"), m)


def reimprimir_pin(_):
    m = modal("Reimprimir el cupón del ticket 004861", parrafo("Sale con «REIMPRESIÓN» y el número <b>0205</b>.")
              + pin_row("Después del sorteo pide el PIN del Dueño y queda registrado."),
              SP + btn("Volver", "sec") + btn("Reimprimir", "pri", "printer"), 480)
    m = con_nota(m, f"Solo después de elegido el ganador; antes, «Reimprimir» saca el papel sin preguntar. Con el Dueño ya verificado no se ve el campo de PIN. PIN equivocado: «{E_PIN}» "
                    "Un cupón con todos sus números anulados no tiene «Reimprimir».")
    return sorteo_marco("Reimprimir después del sorteo", sorteo_c("ganador"), m)


# ------------------------------------------------------------------ 3 · el formulario
def formulario(titulo="Sorteo nuevo", cab=None, nombre=NOMBRE, premio=PREMIO, fechas=("26/12/2026", "05/01/2027", "06/01/2027"), monto="10.000", enlace=ENLACE,
               errs=None, bloqueado=False, arriba="", busca=""):
    """El formulario aprobado (gen.sorteo_nuevo). errs: premio, sortea, monto, enlace. bloqueado: con números entregados."""
    errs = errs or {}
    cab = cab or estado("Borrador", "info") + SUCIO + btn("Guardar borrador", "sec", None, 32) + btn("Guardar y activar", "pri", "check", 32)
    if bloqueado:
        t_premio = tabla([("Producto", None, "l"), ("Cantidad", 90, "l"), ("Costo", 90, "r"), ("Te cuesta", 100, "r")],
                         [[n, f"<b>{q}</b>", pesos(c), f"<b>{pesos(q * c)}</b>"] for n, q, c in premio], None, 38, "Premio")
        busc = ""
    else:
        t_premio = tabla([("Producto", None, "l"), ("Cantidad", 90, "l"), ("Costo", 90, "r"), ("Te cuesta", 100, "r"), ("", 70, "r")],
                         [[n, cantidad(q), pesos(c), f"<b>{pesos(q * c)}</b>", btn("Sacar", "sec", None, 28)] for n, q, c in premio], None, 38, "Premio")
        b = buscar("Escaneá o buscá un producto para sumarlo al premio", busca)
        if "premio" in errs:
            b = b.replace(f"border: 1px solid {BORDE}", f"border: 2px solid {RED}", 1)
        busc = fila(b, al="center") + (err(errs["premio"]) if "premio" in errs else "")
    f_sortea = field("Se sortea el", fechas[2], fid="s3")
    if "sortea" in errs:
        f_sortea = f_sortea.replace("border: 1px solid #8793A3", f"border: 2px solid {RED}", 1)
    f_monto = field("Un número cada", monto, suffix="$", fid="s5")
    if "monto" in errs:
        f_monto = con_error(f_monto, errs["monto"])
    f_enlace = field("Enlace del grupo, para el QR del cupón (opcional)", enlace, fid="s7")
    if "enlace" in errs:
        f_enlace = con_error(f_enlace, errs["enlace"])
    ejemplos = "" if "monto" in errs else f'<p style="margin: -4px 0 0; font-size: 12.5px; color: {INK2}">Una compra de $9.999 no lleva número · $35.000 lleva 3 · $80.000 lleva 5.</p>'
    reglas = (sec("Premio") + busc + t_premio
              + sec("Cuándo") + fila(field("Compras desde", fechas[0], fid="s1"), field("Compras hasta", fechas[1], fid="s2"), f_sortea, field("Plazo para retirar", "7", suffix="días", fid="s4"))
              + (err(errs["sortea"]) if "sortea" in errs else "")
              + sec("Números") + fila(f_monto, field("Tope por compra", "5", suffix="números", fid="s6"), al="flex-start" if "monto" in errs else "flex-end") + ejemplos)
    if bloqueado:
        cand = f'<div style="display: flex; align-items: center; gap: 6px; font-size: 12.5px; font-weight: 700; color: {INK2}">{icon("lock", 14)}Solo lectura: ya se entregaron números</div>'
        reglas = f'<div style="flex: none; background: {BG}; border: 1px solid {LINE}; border-radius: 6px; padding: 8px 10px; display: flex; flex-direction: column; gap: 10px">{cand}{reglas}</div>'
    return panel(arriba + fila(field("Nombre", nombre, fid="sn")) + reglas
                 + sec("Grupo de WhatsApp") + fila(f_enlace)
                 + SP + pin_row("Guardar un sorteo pide el PIN del Dueño y queda registrado."), flex="1.25", title=titulo, right=cab)


def vista_cupon(cupon_html, *notas):
    prev = (f'<div style="flex: 1; min-height: 0; display: flex; gap: 12px"><div style="flex: none; background: {BG}; border: 1px solid {LINE}; border-radius: 6px; padding: 12px; align-self: flex-start; display: flex; overflow: hidden">'
            f'<div style="width: 230px; height: 430px; overflow: hidden; border: 1px solid {LINE}"><div style="width: 576px; transform: scale(.4); transform-origin: 0 0">{cupon_html}</div></div></div>'
            f'<div style="flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 10px">' + "".join(anot(n) for n in notas) + '</div></div>')
    return panel(prev, title="Así sale el cupón")


def editar_con_numeros(_):
    izq = formulario(NOMBRE, estado("En marcha") + SUCIO + btn("Guardar", "pri", "check", 32), nombre="Sorteo de Reyes", bloqueado=True)
    return sorteo_marco("Editar un sorteo con números entregados", izq + derecha(costo(), vista_cupon(
        cupon2(nombre="SORTEO DE REYES"),
        "Se abre con «Editar» desde el sorteo. Con números entregados se cambian solo el nombre y el enlace: lo demás va con el candado de las ofertas, sin «Sacar», sin «− 1 +» y sin el buscador del premio.",
        "Sin números entregados (programado) es el formulario de «Sorteo nuevo» entero, con el estado del sorteo y un solo botón, «Guardar».",
        "Si el servidor lo rechaza igual: «Ya se entregaron números: solo se cambian el nombre y el enlace.», arriba del formulario, en rojo. Guardando: el botón apagado, sin cambiar el texto.")))


def errores(_):
    izq = formulario(premio=PREMIO[:2], fechas=("26/12/2026", "05/01/2027", "04/01/2027"), monto="0", enlace="chat.whatsapp.com/Ejemplo0192ElMolino", busca="Turrón Georgalos 90 g",
                     errs={"premio": E_COSTO, "sortea": E_FECHA, "monto": E_MONTO, "enlace": E_ENLACE})
    c3 = sum(q * c for _, q, c in PREMIO[:2])
    return sorteo_marco("Sorteo nuevo · errores", izq + derecha(costo(c3), vista_cupon(
        cupon2(premio=PREMIO[:2], sortea="lunes 04/01/2027", retira="11/01/2027"),
        "Cada error va debajo de su campo, con el borde rojo; el de la fecha ocupa el renglón entero. Salen al tocar «Guardar y activar»; «Guardar borrador» guarda igual. El foco va al primer campo con error.",
        "El producto sin costo no se suma: el error queda debajo del buscador hasta que se busca otro. Con el premio vacío, en ese mismo lugar: «Sumá al menos un producto al premio.»",
        "Con el monto mal no se ve el renglón de ejemplos. Guardando: los dos botones apagados, sin cambiar el texto.")))


def otro_en_marcha(_):
    izq = formulario(nombre="Vuelta al cole", premio=COLE, fechas=("01/02/2027", "13/02/2027", "14/02/2027"), enlace="", arriba=aviso("err", E_OTRO, ""))
    return sorteo_marco("Sorteo nuevo · ya hay otro en marcha", izq + derecha(costo(945000), vista_cupon(
        cupon2(nombre="VUELTA AL COLE", premio=COLE, sortea="domingo 14/02/2027", retira="21/02/2027", qr=False),
        "Lo contesta «Guardar y activar» cuando hay otro sorteo programado o en marcha: el aviso va arriba del formulario y no se activó nada. «Guardar borrador» sigue andando.",
        "Sin enlace, la vista del cupón sale sin QR ni la frase del grupo.")))


def sin_margen(_):
    return sorteo_marco("Sorteo nuevo · margen sin calcular", formulario() + derecha(costo(margen=False), vista_cupon(
        cupon2(),
        f"Sin ventas en el mes, o con un margen de 0 o menos, «Se paga con» dice «{SIN_MARGEN}» y no se ve el renglón «De cada $100…». El costo del premio se ve siempre.",
        "Igual en el detalle del sorteo. No traba guardar ni activar.")))


# ------------------------------------------------------------------ 4 · error de carga y lista larga
def lista_error(_):
    p = panel(fila(buscar("Buscar un sorteo"), filtros(["Todos", "En marcha", "Borradores", "Terminados"], 0), al="center", gap=12)
              + aviso("err", "No se pudieron cargar los sorteos.", "", "Reintentar")
              + anot("Va en el lugar de la tabla, sin las tarjetas. Reintentando: el botón apagado, «Reintentando…». "
                     "En el detalle, en el lugar de los dos paneles: «No se pudo cargar el sorteo.» con «Reintentar», o «Ese sorteo no existe.» con «Volver a la lista». "
                     "Si falla solo la lista de ventas y cupones: «No se pudieron cargar los cupones.» con «Reintentar», en el lugar de la tabla."), pad=12)
    return sorteo_marco("Lista de sorteos · no cargó", p, lista_=True, col=True)


MAS_VENTAS = [("31/12 17:31", "004829", "$21.000", "0189 y 0190", "", "", ""),
              ("31/12 17:02", "004822", "$10.900", "0188", "", "", ""),
              ("31/12 16:48", "Cupón gratis", "—", "0187", "", "", ""),
              ("31/12 16:15", "004817", "$64.250", "0182 a 0186", "Tope de 5", "", ""),
              ("31/12 13:10", "004809", "$13.300", "0181", "", "", ""),
              ("31/12 12:52", "004803", "$38.100", "0178 a 0180", "", "", ""),
              ("31/12 12:20", "004798", "$20.400", "0176 y 0177", "", "", ""),
              ("31/12 11:47", "004791", "$15.000", "0175", "", "", "")]


def tabla_larga(filas, cuenta):
    """La lista con desplazamiento propio, corrida hasta el final: encabezado fijo, barra y «Ver más» en el último renglón."""
    cols = [("Cuándo", 96, "l"), ("Ticket", 96, "l"), ("Total", 90, "r"), ("Números", 160, "l"), ("", None, "l")]

    def cell(c, v, head=False):
        t, wd, al = c
        ws = f"width: {wd}px; flex: none" if wd else "flex: 1; min-width: 0"
        return f'<span role="{"columnheader" if head else "cell"}" style="{ws}; text-align: {"right" if al == "r" else "left"}; {NW}">{v}</span>'

    def acl(t, k, b):
        e = "" if not t else (estado(t, k) if k else gris(t))
        return f'<span style="display: flex; align-items: center; gap: 10px">{e}{btn(b, "sec", None, 28) if b else ""}</span>'
    out = f'<div role="row" style="flex: none; display: flex; gap: 10px; height: 26px; align-items: center; padding: 0 22px 0 12px; background: {NAVY}; color: #fff; font-size: 11.5px; font-weight: 700">' + "".join(cell(c, c[0], True) for c in cols) + '</div>'
    cuerpo = ""
    for a, b, c, d, t, k, bt in filas:
        cuerpo += f'<div role="row" style="flex: none; display: flex; gap: 10px; height: 38px; align-items: center; padding: 0 22px 0 12px; {ROW}">' + "".join(cell(x, v) for x, v in zip(cols, [a, b, c, f"<b>{d}</b>", acl(t, k, bt)])) + '</div>'
    cuerpo += f'<div role="row" style="flex: none; display: flex; gap: 10px; height: 46px; align-items: center; justify-content: center; padding: 0 22px 0 12px">{gris(cuenta)}{btn("Ver más", "sec", None, 30)}</div>'
    return (f'<div role="table" aria-label="Ventas y cupones" style="flex: 1; min-height: 0; border: 1px solid {LINE}; border-radius: 6px; overflow: hidden; font-size: 13.5px; display: flex; flex-direction: column">{out}'
            f'<div style="flex: 1; min-height: 0; position: relative; overflow: hidden; display: flex; flex-direction: column; justify-content: flex-end">{cuerpo}'
            f'<span aria-hidden="true" style="position: absolute; bottom: 3px; height: 24%; right: 3px; width: 6px; border-radius: 3px; background: #8793A3"></span></div></div>')


def lista_larga(_):
    g = por_sortear("Se elige desde el 06/01",
                    "La lista llega de a 50, primero lo último, y tiene desplazamiento propio: el encabezado queda fijo y el pie con «Suspender el sorteo» no se mueve. "
                    "Al final, la cuenta y «Ver más», que trae los 50 siguientes y deja el foco en el primero nuevo; cargando, el botón apagado. Con todo a la vista no hay renglón final. "
                    "Buscar «0147» o «004655» deja solo ese cupón; sin resultados: «Ningún cupón con ese número o ticket.»")
    pie_fijo = PIE_SUSPENDER.replace(SP, "", 1)
    return sorteo_marco("Ventas y cupones · lista larga",
                        detalle(estado("En marcha"), g, gris("Hoy 2 de 10") + btn("Imprimir un cupón gratis", "sec", "printer", 32),
                                pie_html=pie_fijo, tabla_html=tabla_larga(VENTAS + MAS_VENTAS, "Se ven 50 de 94")))


# ------------------------------------------------------------------ 5 · papel
def cupon_cinco(_):
    return papel("Cupón del sorteo · cinco números y sin enlace · 80 mm", cupon2(("0206", "0207", "0208", "0209", "0210"), "Ticket 004866 · 02/01/2027 11:30", qr=False), 770)


LAMINAS = [("P-Sorteo-cajero-1920", cajero), ("P-Sorteo-cajero-sin-sorteo-1920", cajero_vacio), ("P-Sorteo-cajero-cupon-gratis-pin-1920", cajero_pin),
           ("P-Sorteo-programado-1920", programado), ("P-Sorteo-suspendido-1920", suspendido), ("P-Sorteo-reanudar-1920", reanudar),
           ("P-Sorteo-retirar-1920", retirar), ("P-Sorteo-retirado-1920", retirado), ("P-Sorteo-plazo-vencido-1920", plazo_vencido),
           ("P-Sorteo-ganador-anulado-1920", ganador_anulado), ("P-Sorteo-elegir-otro-1920", elegir_otro), ("P-Sorteo-otro-ganador-1920", otro_ganador),
           ("P-Sorteo-elegir-ganador-pin-incorrecto-1920", pin_incorrecto), ("P-Sorteo-reimprimir-pin-1920", reimprimir_pin),
           ("P-Sorteo-editar-con-numeros-1920", editar_con_numeros), ("P-Sorteo-nuevo-errores-1920", errores),
           ("P-Sorteo-nuevo-otro-en-marcha-1920", otro_en_marcha), ("P-Sorteo-nuevo-sin-margen-1920", sin_margen),
           ("P-Sorteos-error-1920", lista_error), ("P-Sorteo-lista-larga-1920", lista_larga),
           ("P-Cupon-sorteo-cinco-sin-qr-80mm", cupon_cinco)]

if __name__ == "__main__":
    solo = set(sys.argv[1:])
    hechas = []
    for nombre, fn in LAMINAS:
        if solo and nombre not in solo:
            continue
        assert nombre not in APROBADAS     # las aprobadas no se pisan
        ruta = os.path.join(AQUI, "project", f"{nombre}.dc.html")
        html = fn(1920).replace("</title>", " · sorteo, estados que faltaban · 2027-01-01</title>", 1)
        open(ruta, "w", encoding="utf-8").write(html)
        hechas.append(nombre)
    print(len(hechas), "láminas:", " ".join(hechas))
