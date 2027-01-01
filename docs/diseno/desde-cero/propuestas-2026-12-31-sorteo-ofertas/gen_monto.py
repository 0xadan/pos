"""Descuento por monto (RF-14, RF-84, RN-18, RN-31, T-NUE-160): los estados que no tenían lámina, a 1920 y en papel.

Base, sin tocar: P-Oferta-monto-1920, C-Venta-descuento-por-monto-1920 y C-Venta-falta-para-descuento-1920 (gen.py).
Piezas: las de la oferta por categoría (gen_categoria.py), C-Descuento-1920 y C-Devolucion-1920 (src/caja.py).

Uso: python3 -B gen_monto.py [Nombre…]   (escribe solo sus láminas en project/; no toca las de los otros generadores)
Ver: make lienzo LIENZO=<esta carpeta> SALIDA=<carpeta temporal> PANTALLAS="…".

No hay piezas nuevas. Van los siete tipos y no va la pestaña «Sorteos» (llega con su tarea).
Los importes se calculan acá, en centavos. Con margen mínimo 10 % el motivo «No cubre la comisión» no puede salir
(la comisión más alta es 6,3 %): aparece solo con un margen mínimo más bajo que la comisión.
Orden de «Quedan afuera solos»: los que salieron (el último primero), los más vendidos en 30 días y, al final, los que se pueden sumar.
El celular va aparte: docs/diseno/android/04w-pantallas.html.
"""
import os, sys
AQUI = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, AQUI)
from gen import *  # noqa: E402,F401  piezas del lienzo y de la propuesta
from gen_escalera import conviene_vacio, fue, SIN_VENTAS  # noqa: E402
from gen_categoria import lam, A, evalua, con_error, renglon_caja, SUMAR, SUMANDO, M_VUELVE, CON_VENTAS, E_DESC_CAMPO, E_SUMAR  # noqa: E402
from caja import con_modal, modal, seg as seg_c, radio, pin_row, err, big, ibtn  # noqa: E402

TITM = "5 % llevando $30.000 o más"
MN = 1000
M_NUEVO_M = ("Producto nuevo", "info")
M_LIBRE = ("De precio libre", "off")
E_IMP = "Escribí desde qué importe vale."
E_NINGUNO_M = "Ningún producto llega a tu margen con ese descuento."
FRASE_VACIA_M = "Para ver cuánto ganás, escribí el importe y el descuento."
SIN_EJEMPLO = "Todavía no hay un ticket de $30.000 o más para mostrar de ejemplo."
E_PAGARIA = "Con ese descuento el cliente pagaría más: pierde el descuento por monto."
CUENTA = "64 de 1.312 · 41 no llegan a tu margen · 19 sin costo cargado · 4 de precio libre"
FUE_M = [("Tickets de $30.000 o más por día", "3,2 · antes 2,1"), ("Descontaste en 38 tickets", "$41.800")]
TXT_MONTO = "Descuento 5 % por llevar $30.000 o más"


# ------------------------------------------------------------------ quién queda afuera
def libre(n):
    return {"n": n, "p": None, "c": None, "motivo": M_LIBRE, "est": False, "det": "", "acc": "", "error": None}


def afuera_m(filas, pb=MONTO_PB, mn=MN, barra=None):
    """«Quedan afuera solos» de la lámina aprobada, con «Sumarlo», el error en su renglón y la barra cuando no entra."""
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
        if p is None:
            vals = ["—", "—", "—", "—"]
            motivo = M_LIBRE
        else:
            real = evalua(p, c, f["est"], pb, mn)
            motivo = real if f["motivo"] == "auto" else f["motivo"]
            assert motivo is not None, f["n"]
            if motivo in (M_NUEVO_M, M_VUELVE):
                assert real is None, f["n"]
            else:
                assert real == motivo and motivo is not M_COMISION, (f["n"], real)
            con = p - desc(p, pb)
            costo = "—" if c is None else pesos(c) + (sub("estimado") if f["est"] else "") + (sub(f["det"], AMB) if f["det"] else "")
            vals = [pesos(p), f"<b>{pesos(con)}</b>", costo, "—" if c is None or f["est"] else gana(con, c)]
        fallo = f'<div role="alert" style="padding: 0 {der}px 7px 12px">{err(f["error"])}</div>' if f["error"] else ""
        prod = f'<div style="{NW}">{f["n"]}</div><div style="margin-top: 1px">{estado(*motivo)}</div>'
        cuerpo += (f'<div style="flex: none; {ROW}"><div role="row" style="display: flex; gap: 10px; height: 46px; align-items: center; padding: 0 {der}px 0 12px">'
                   + "".join(cell(col, v) for col, v in zip(cols, [prod] + vals + [f["acc"]])) + f'</div>{fallo}</div>')
    riel = ""
    if barra:
        riel = (f'<span aria-hidden="true" style="position: absolute; top: 0; bottom: 0; right: 0; width: 12px; background: {BG}; border-left: 1px solid {LINE}"></span>'
                f'<span aria-hidden="true" style="position: absolute; top: {barra[0]}%; height: {barra[1]}%; right: 3px; width: 6px; border-radius: 3px; background: #8793A3"></span>')
    return (f'<div role="table" aria-label="Quedan afuera" style="flex: 0 1 auto; min-height: 0; display: flex; flex-direction: column; border: 1px solid {LINE}; border-radius: 6px; overflow: hidden; font-size: 13.5px">{out}'
            f'<div style="flex: 0 1 auto; min-height: 0; overflow: hidden; position: relative; display: flex; flex-direction: column">{cuerpo}{riel}</div></div>')


AZUCAR = A("Azúcar Ledesma 1 kg", 140000, 129000, M_MARGEN, det="subió el 19/12")
ACEITE = A("Aceite Natura 900 ml", 340000, 305000, M_MARGEN)
HUEVOS = A("Huevos maple", 690000, 610000, M_MARGEN)
PAPA = A("Papa negra, el kilo", 110000, 70000, M_COSTO, est=True)
PAN = A("Pan francés, el kilo", 280000, None, M_COSTO)
BASE_M = [AZUCAR, ACEITE, HUEVOS, PAPA, PAN]                      # la lista de la lámina aprobada


def sin_fechas(filas):
    return [dict(f, det="", acc="") for f in filas]


# ------------------------------------------------------------------ la ficha
def izquierda_m(modo, titulo=TITM, imp="30.000", d="5", m="10", lista="", cuenta=None, arriba="", e_imp=None, e_d=None, e_abajo=None, sucio=False,
                desde="10/12/2026", hasta="10/01/2027", dias="Todos los días", nota_=""):
    """modo: nueva | borrador | vigente | ventas | terminada. cuenta: «64 de 1.312 · …»; sin ella no se ve «Quedan afuera solos»."""
    f_i = field("Llevando desde", imp, suffix="$", fid="m1")
    f_d = field("Descuento", d, suffix="%", fid="m2")
    f_m = field("Margen mínimo", m, suffix="%", fid="m3")
    if e_imp:
        f_i = con_error(f_i, e_imp)
    if e_d:
        f_d = con_error(f_d, e_d)
    bloque = tipo(6) + fila(f_i, f_d, f_m, al="flex-start" if (e_imp or e_d) else "flex-end") + (err(e_abajo) if e_abajo else "")
    if modo == "ventas":
        cand = f'<div style="display: flex; align-items: center; gap: 6px; font-size: 12.5px; font-weight: 700; color: {INK2}">{icon("lock", 14)}Solo lectura: ya tuvo ventas</div>'
        bloque = f'<div style="flex: none; background: {BG}; border: 1px solid {LINE}; border-radius: 6px; padding: 8px 10px; display: flex; flex-direction: column; gap: 10px">{cand}{bloque}</div>'
    guardar = btn("Guardar", "pri", "check", 32, "" if sucio else APAG)
    borrador = estado("Borrador", "info") + (SUCIO if sucio else "") + btn("Guardar borrador", "sec", None, 32) + btn("Guardar y activar", "pri", "check", 32)
    cab = {"nueva": borrador, "borrador": borrador, "vigente": estado("Vigente") + (SUCIO if sucio else "") + guardar, "ventas": estado("Vigente") + guardar,
           "terminada": estado("Terminada", "off") + btn("Repetir la oferta", "pri", "plus", 32)}[modo]
    quedan = sec("Quedan afuera solos", gris(cuenta)) + lista + (anot(nota_) if nota_ else "") if cuenta else ""
    pie_ = pie_terminar() if modo in ("vigente", "ventas") else ""
    return panel(arriba + fila(field("Título", titulo, fid="mt")) + bloque
                 + sec("Cuándo") + fila(field("Desde", desde, fid="m4"), field("Hasta", hasta, fid="m5"), sel("Días", dias))
                 + quedan + pie_, flex="1.25", title="Oferta nueva" if modo == "nueva" else titulo, right=cab)


def conviene_m():
    """«¿Conviene?» de la lámina aprobada: el ticket de ejemplo."""
    rows = []
    for c, n, det, p, co, r, no in TK:
        d = desc(p, MONTO_PB) if no is None else 0
        rows.append([f"{c} · {n}" if "kg" in c else f"{c} {n}", pesos(p), gris(no) if no else pesos(-d), f"<b>{pesos(p - d - co)}</b>"])
    g = T_PAGA - T_COSTO
    return panel(bigw(pesos(g), f"Ganás con este ticket de ejemplo · {pct(g, T_COSTO)} sobre el costo")
                 + tabla([("Producto", None, "l"), ("Importe", 80, "r"), ("5 %", 140, "r"), ("Ganás", 84, "r")], rows, None, 28, "Ejemplo de un ticket")
                 + kv([("Total del ticket", pesos(T_TOTAL)), (f"5 % sobre {pesos(T_BASE)}", pesos(-T_DESC)), ("El cliente paga", pesos(T_PAGA)), ("Sin el descuento ganabas", pesos(T_TOTAL - T_COSTO)),
                       (f"Con la comisión más alta (tarjeta en un pago, {pct(COMISION_PB, 10000)}) te quedan", pesos(g - comision(T_PAGA)))]), title="¿Conviene?", flex="none")


def le_fue_m(cartel=True):
    """Con el ejemplo a la vista la columna derecha queda llena: la nota va a la izquierda, como en la lámina aprobada."""
    return fue(kv(FUE_M) + (CARTEL if cartel else ""))


# ------------------------------------------------------------------ 1 · ficha: nueva, errores, borrador, con ventas y terminada
def nueva(_):
    return lam("Por monto · oferta nueva", izquierda_m("nueva", titulo="", imp="", d="", desde="01/01/2027", hasta="")
               + derecha(conviene_vacio(FRASE_VACIA_M),
                         fue(SIN_VENTAS + anot("Así arranca al elegir «Por monto»: en lugar de Productos y Precio van «Llevando desde», «Descuento» y «Margen mínimo»; el resto de la ficha es el de siempre. "
                                               "El margen mínimo arranca con el de Configuración. Al escribir el importe y el descuento, el título se completa solo («5 % llevando $30.000 o más») "
                                               "y aparecen «Quedan afuera solos» y el ejemplo. Sin teclas nuevas."))))


def errores(_):
    return lam("Por monto · errores de campo", izquierda_m("nueva", titulo="", imp="", d="0", e_imp=E_IMP, e_d=E_DESC_CAMPO, sucio=True, desde="01/01/2027", hasta="31/01/2027")
               + derecha(conviene_vacio(FRASE_VACIA_M),
                         fue(SIN_VENTAS + anot("El error va debajo de su campo, con el borde rojo; sale al guardar o al salir del campo y se va al corregirlo. "
                                               "Con errores no se manda nada y el foco va al primer campo marcado. El importe vacío o en cero usa el mismo texto. "
                                               "El margen mínimo usa el error de siempre."))))


def borrador(_):
    return lam("Por monto · borrador, sin ticket de ejemplo", izquierda_m("borrador", lista=afuera_m(sin_fechas(BASE_M)), cuenta=CUENTA, desde="01/01/2027", hasta="31/01/2027")
               + derecha(conviene_vacio(SIN_EJEMPLO),
                         fue(SIN_VENTAS + anot("El ejemplo es el último ticket real que llega al monto; si no hay ninguno, va esta frase y nada más: no se inventa un ticket. Vale igual con la oferta vigente. "
                                               "Con un ticket para mostrar, «¿Conviene?» es el de la lámina aprobada, también en el borrador. "
                                               "En un borrador la lista se calcula cada vez que se abre: no hay fechas de salida ni «Sumarlo». Sin cartel ni WhatsApp hasta activarla."))))


def con_ventas(_):
    return lam("Por monto · con ventas", izquierda_m("ventas", lista=afuera_m(BASE_M, barra=(0, 40)), cuenta=CUENTA, arriba=CON_VENTAS,
                                                   nota_="Con ventas no se tocan el tipo, el importe, el descuento ni el margen mínimo; «Sumarlo» sigue andando. Es el candado de las otras ofertas.")
               + derecha(conviene_m(), le_fue_m()))


def terminada(_):
    return lam("Por monto · terminada", izquierda_m("terminada", lista=afuera_m(BASE_M), cuenta=CUENTA, arriba=aviso("info", "", "Esta oferta ya terminó: se puede ver, no cambiar."), hasta="31/12/2026",
                                                  nota_="Terminada o vencida: sin «Guardar», «Sumarlo» ni «Terminar la oferta», y con todos los campos apagados. El único botón es «Repetir la oferta». "
                                                        "La lista queda como estaba el último día. No lleva cartel ni WhatsApp.")
               + derecha(conviene_m(), le_fue_m(cartel=False)))


# ------------------------------------------------------------------ 2 · ficha: ninguno afuera, ninguno participa, «Sumarlo» y lista larga
def ninguno_afuera(_):
    return lam("Por monto · ninguno afuera", izquierda_m("vigente", lista=afuera_m([]), cuenta="0 de 1.312",
                                                       nota_="Con todos adentro queda el renglón «Ninguno.» y la cuenta sin motivos: la sección no se esconde. En la cuenta, un motivo que está en cero no se nombra.")
               + derecha(conviene_m(), le_fue_m()))


def ninguno_participa(_):
    pb = 4000
    prods = [("Coca-Cola 2,25 L", 395000, 300080), ("Yerba Playadito 1 kg", 465000, 340000), ("Leche La Serenísima 1 L", 185000, 138000), ("Pan lactal Fargo blanco", 320000, 235000),
             ("Azúcar Ledesma 1 kg", 140000, 129000), ("Aceite Natura 900 ml", 340000, 305000), ("Huevos maple", 690000, 610000), ("Galletitas Criollitas 3 u.", 235000, 170000)]
    filas = [A(n, p, c) for n, p, c in prods]
    assert all(evalua(p, c, False, pb, MN) is M_MARGEN for _, p, c in prods)
    return lam("Por monto · ningún producto llega al margen",
               izquierda_m("nueva", titulo="40 % llevando $30.000 o más", d="40", lista=afuera_m(filas[:7], pb, barra=(0, 24)),
                           cuenta="1.312 de 1.312 · 1.289 no llegan a tu margen · 19 sin costo cargado · 4 de precio libre", e_abajo=E_NINGUNO_M, sucio=True, desde="01/01/2027", hasta="31/01/2027")
               + derecha(conviene_vacio(E_NINGUNO_M),
                         fue(SIN_VENTAS + anot("Lo contesta el servidor al tocar «Guardar y activar» o «Activar»: la oferta no se activa sin participantes y acá no hay PIN para forzarla. "
                                               "El renglón rojo se va al cambiar el descuento o el margen. «¿Conviene?» ya lo dice antes de guardar. «Guardar borrador» anda igual. "
                                               "Si una oferta vigente se queda sin productos, va lo dibujado para la de categoría: estado «Sin productos», el aviso ámbar y «Sacá el cartel»."))))


ARROZ = A("Arroz Gallo Oro 1 kg", 210000, 192000, M_MARGEN, det="subió el 01/01", error=E_SUMAR)
FIDEOS = A("Fideos Matarazzo 500 g", 145000, 118000, M_VUELVE, det="salió el 22/12", acc=SUMAR)
ALFAJOR = A("Alfajor Guaymallén triple", 60000, 42000, M_NUEVO_M, acc=SUMANDO)
OREO = A("Galletitas Oreo 118 g", 199000, 150000, M_NUEVO_M, acc=SUMAR, error="Algo falló. Probá de nuevo.")


def sumarlo(_):
    filas = [ARROZ, FIDEOS, ALFAJOR, OREO]
    return lam("Por monto · «Sumarlo», en curso y con error",
               izquierda_m("vigente", lista=afuera_m(filas, barra=(91, 9)), cuenta="67 de 1.315 · 42 no llegan a tu margen · 19 sin costo cargado · 4 de precio libre · 2 para sumar",
                           nota_="Un producto nuevo espera «Sumarlo» con «Producto nuevo»; el que salió y hoy cumple, con «Vuelve a cumplir». Mientras se suma, el botón queda apagado (Alfajor). "
                                 "El error va en su renglón: si dejó de cumplir, pasa a su motivo y pierde el botón (Arroz); si fue otra falla, el botón se prende de nuevo (Oreo). "
                                 "Lo ya cargado en un ticket antes de sumarlo no recibe el descuento. Acá la lista está corrida hasta el final.")
               + derecha(conviene_m(), le_fue_m()))


def lista_larga(_):
    harina = A("Harina Pureza 1 kg", 120000, 111000, M_MARGEN, det="subió el 12/12")
    filas = [AZUCAR, harina, libre("Fiambres, importe libre"), ACEITE, PAN, HUEVOS]
    return lam("Por monto · lista larga", izquierda_m("vigente", lista=afuera_m(filas, barra=(0, 9)), cuenta="67 de 1.315 · 42 no llegan a tu margen · 19 sin costo cargado · 4 de precio libre · 2 para sumar",
                                                      nota_="Desplazamiento propio, con el encabezado fijo. Orden: los que salieron, del último al primero; después los más vendidos en 30 días, "
                                                            "y al final los que se pueden sumar (la cuenta avisa: «2 para sumar»). El de precio libre lleva su motivo y rayas: suma para llegar al monto y no recibe el descuento. "
                                                            "Si la cuenta no entra en el renglón, los motivos bajan a un segundo renglón, a la derecha.")
               + derecha(conviene_m(), le_fue_m()))


# ------------------------------------------------------------------ 3 · la caja: el descuento a mano contra el de monto
def filas_tk(items, elegido=-1):
    return "".join(renglon_caja(c, d, det, p, r, i == (len(items) - 1 if elegido == -1 else elegido)) for i, (c, d, det, p, _, r, _) in enumerate(items))


def fila_aj(ic, texto, det, importe, color=INK, elegido=False):
    bg = f"background: {SEL}; box-shadow: inset 4px 0 0 {NAVY}" if elegido else ""
    quitar = (f'<button type="button" aria-label="Quitar del ticket" title="Quitar del ticket" style="width: 26px; height: 26px; flex: none; margin-left: 2px; border-radius: 5px; border: 1px solid #D9A19C; background: #fff; color: {RED}; display: flex; align-items: center; justify-content: center">{icon("x", 14)}</button>'
              if elegido else '<span style="width: 26px; flex: none; margin-left: 2px"></span>')
    return (f'<div role="row" style="display: flex; align-items: center; gap: 10px; height: 38px; padding: 0 14px; {ROW}; {bg}">'
            f'<span style="width: 20px; flex: none; display: flex; justify-content: center; color: {INK2}">{icon(ic, 16)}</span><span style="width: 68px; flex: none"></span>'
            f'<span style="flex: 1; min-width: 0; display: flex; align-items: center; gap: 10px; font-weight: {700 if elegido else 500}; {NW}">{texto}</span>'
            f'<span style="width: 118px; flex: none; color: {INK2}; font-size: 12.5px; text-align: right; white-space: nowrap">{det}</span>'
            f'<span style="width: 92px; flex: none; text-align: right; font-weight: 700; color: {color}">{importe}</span>{quitar}</div>')


def aj_monto(base=T_BASE, importe=T_DESC):
    return fila_aj("percent", TXT_MONTO, f"sobre {pesos(base)}", pesos(-importe))


def caja_lam(titulo, rows, total, nota_, articulos="Total · 12 artículos · 1,475 kg"):
    b = caja_body(1536, centro=rows, aviso_html=None, total=pesos(total)).replace("Total · 11 artículos · 0,925 kg", articulos)
    viejo = '<div style="display: flex; gap: 8px; align-items: center; padding: 0 12px 10px; ">'
    assert viejo in b
    return P(titulo, 1536, b.replace(viejo, '<div style="margin: 0 12px 10px">' + anot(nota_) + '</div>' + viejo, 1))


def caja_mano_gana(_):
    mano = desc(T_TOTAL, 1000)
    assert mano > T_DESC and T_TOTAL - mano == 2821500
    rows = filas_tk(TK, None) + fila_aj("percent", "Descuento", "10 %", pesos(-mano), elegido=True)
    return caja_lam("Venta · el descuento a mano gana al de monto", rows, T_TOTAL - mano,
                    "El descuento a mano al total (−$3.135) le conviene más al cliente que el de monto (−$1.147,50): queda solo el de mano, en su renglón de siempre, y el de monto no se ve. "
                    "Nunca se suman los dos. Si empatan, queda el de monto. Al quitar el de mano (su cruz o Supr), vuelve solo el renglón «Descuento 5 % por llevar $30.000 o más». "
                    "El recargo a mano se calcula sobre el total ya con el descuento que quedó. Con el cobro abierto nada de esto cambia.")


def caja_en_pausa(_):
    pausa = fila_aj("percent", f'Descuento{estado("En pausa", "t")}', "−$500 sin aplicar", "$0", INK2, elegido=True)
    return caja_lam("Venta · descuento a mano en pausa", filas_tk(TK, None) + pausa + aj_monto(), T_PAGA,
                    "El descuento a mano al total (−$500) es menor que el de monto: queda a la vista, en pausa, con el ícono y las palabras «En pausa», y no suma ($0). "
                    "Va arriba del renglón del monto, que sigue último. Se elige con clic o con las flechas y se quita con su cruz o con Supr, como cualquier renglón. "
                    "Si el ticket baja de $30.000 o el de monto se va, vuelve solo con su importe y el renglón deja de decir «En pausa». No se imprime ni cuenta en los informes mientras está en pausa.")


def m_descuento(cuanto, unidad, total_radio, solo_on, nuevo, derecha_txt, extra, apagado=False, e_campo=None):
    f_c = field("Cuánto", cuanto, fid="d1")
    if e_campo:
        f_c = f_c.replace("border: 1px solid #8793A3", f"border: 2px solid {RED}", 1)
    return modal("Descuento o recargo", seg_c(["Descuento", "Recargo"]) + f'<div style="display: flex; gap: 12px; align-items: flex-end">{f_c}<div style="width: 130px">{seg_c(["%", "$"], unidad, True)}</div></div>'
                 + (err(e_campo) if e_campo else "")
                 + f'<div><div style="font-size: 12px; font-weight: 600; color: {INK2}">Se aplica a</div>{radio("Todo el ticket", not solo_on, "· " + total_radio)}{radio("Solo Galletitas Criollitas 3 u.", solo_on, "· $2.350")}</div>'
                 + (f'<div style="display: flex; gap: 12px; align-items: center"><div style="flex: 1">{big(nuevo, "Nuevo total")}</div><span style="flex: 1; font-size: 13px; color: {INK2}">{derecha_txt}</span></div>' if nuevo else "")
                 + extra,
                 SP + btn("Volver", "sec") + btn("Aplicar el descuento", "pri", "check", 36, "opacity: .45" if apagado else ""), 460)


def caja_previa_no_suma(_):
    m = m_descuento("500", 1, pesos(T_PAGA), False, pesos(T_PAGA), "Descuento de $500, en pausa",
                    aviso("info", "No se suma: vale el descuento por monto.", "")
                    + pin_row("El descuento pide el PIN del Dueño. El recargo no.")
                    + anot("El aviso sale con la vista previa y no frena: al aplicar, el descuento queda en el ticket en pausa. El total no cambia. "
                           "Si el de mano es mayor, el aviso dice «Reemplaza al descuento por monto.» y el nuevo total ya lo muestra solo a él: con 10 %, «$28.215» y «Descuento de $3.135». "
                           "En un recargo, o sin descuento por monto en el ticket, no sale ningún aviso."))
    return P("Descuento a mano que no suma: vale el de monto", 1536, con_modal(1536, m, centro=filas_tk(TK) + aj_monto(), total=pesos(T_PAGA)).replace("Total · 11 artículos · 0,925 kg", "Total · 12 artículos · 1,475 kg"))


TK2 = TK[:6] + TK[7:]                                           # el ticket sin la banana: pasa el monto por poco
T2_TOTAL = sum(x[3] for x in TK2)
T2_BASE = sum(x[3] for x in TK2 if x[6] is None)
T2_DESC = sum(desc(x[3], MONTO_PB) for x in TK2 if x[6] is None)
assert T2_TOTAL == 3036000 and T2_TOTAL - 40000 < MONTO and 40000 < T2_DESC


def caja_previa_rechazada(_):
    m = m_descuento("400", 1, pesos(T2_TOTAL - T2_DESC), True, None, "", pin_row("El descuento pide el PIN del Dueño. El recargo no.")
                    + anot("Con $400 menos en las galletitas el ticket baja de $30.000 y pierde el descuento por monto (−$1.098): el cliente pagaría $698 más. "
                           "La vista previa lo rechaza: el campo en rojo con su error, sin «Nuevo total» y con «Aplicar el descuento» apagado. Se va al cambiar el importe o a qué se aplica. "
                           "Si igual se manda, el servidor contesta la misma frase."), apagado=True, e_campo=E_PAGARIA)
    return P("Descuento a mano rechazado: el cliente pagaría más", 1536,
             con_modal(1536, m, centro=filas_tk(TK2) + aj_monto(T2_BASE, T2_DESC), total=pesos(T2_TOTAL - T2_DESC)).replace("Total · 11 artículos · 0,925 kg", "Total · 11 artículos · 1,025 kg"))


# ------------------------------------------------------------------ 4 · devolución
def m_devolucion(venta, sub_, lineas, derecha_html, boton, apagado=False, motivo=1):
    def l(c, d, imp, dev):
        on = dev != "0"
        return (f'<div style="display: flex; align-items: center; gap: 10px; height: 38px; padding: 0 12px; {ROW}; {"" if on else "color: " + INK2}"><span style="flex: 1; min-width: 0; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; {"font-weight: 600" if on else ""}">{d}</span><span style="font-size: 12.5px; color: {INK2}; white-space: nowrap">compró {c}</span>'
                f'<span style="display: flex; align-items: center; gap: 4px">{ibtn("Devolver uno menos", "minus")}<b style="width: 28px; text-align: center">{dev}</b>{ibtn("Devolver uno más", "plus")}</span><b style="width: 80px; text-align: right">{imp}</b></div>')
    motivos = "".join(radio(t, i == motivo) for i, t in enumerate(["Vencido o en mal estado", "Se equivocó", "Otro"]))
    return modal(f"Devolver productos de la venta {venta}", f'<div style="display: flex; gap: 16px"><div style="flex: 1.4; min-width: 0; display: flex; flex-direction: column; gap: 10px"><div style="border: 1px solid {LINE}; border-radius: 6px">'
                 + "".join(l(*x) for x in lineas) + '</div>'
                 f'<div><div style="font-size: 12px; font-weight: 600; color: {INK2}">Motivo</div><div style="display: flex; gap: 16px">{motivos}</div></div>{pin_row()}</div>'
                 f'<div style="flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 10px">{derecha_html}</div></div>',
                 SP + btn("Volver", "sec") + btn(boton, "danger", None, 36, "opacity: .45" if apagado else ""), 900, sub_)


def se_devuelve(v):
    return f'<div style="border: 1px solid {LINE}; border-radius: 6px; padding: 8px 12px"><div style="font-size: 12px; font-weight: 700; color: {INK2}">Se devuelve</div><div style="font-size: 30px; font-weight: {500 if v == "—" else 900}; letter-spacing: -0.03em; line-height: 1.1; {"color: " + INK2 if v == "—" else ""}">{v}</div></div>'


def caja2(filas):
    out = "".join(f'<div style="display: flex; min-height: 36px; align-items: center; gap: 8px; padding: 0 12px; {ROW if i < len(filas) - 1 else ""}"><span style="flex: 1">{a}</span><b style="white-space: nowrap">{b}</b></div>' for i, (a, b) in enumerate(filas))
    return f'<div style="border: 1px solid {LINE}; border-radius: 6px; font-size: 13.5px">{out}</div>'


V136 = [("3", "Aceite Natura 900 ml", "$12.000", "3"), ("2", "Yerba Playadito 1 kg", "$0", "0"), ("1", "Pan lactal Fargo blanco", "$0", "0"), ("1", "Manteca La Serenísima 200 g", "$0", "0"), ("1", "Fiambres", "$0", "0")]
assert 3 * 400000 + 2 * 465000 + 320000 + 250000 + 500000 == 3200000 and desc(2 * 465000 + 320000 + 250000, 500) == 75000


def devolucion_perdido(_):
    der = (se_devuelve("$11.250")
           + caja2([("Pagó por lo que devuelve", "$12.000"), (f'Menos el descuento que ya no corresponde{sub("Con lo que se queda ya no llega a $30.000.")}', "−$750")])
           + caja2([("Devolvele en efectivo", "$11.250"), ("Por transferencia", "$0")])
           + aviso("info", "No sale nota de crédito.", "Lo devuelto se pagó en efectivo y esa parte no se facturó.")
           + anot("La venta tenía 5 % por llevar $30.000 o más (−$750). Devuelve $12.000 y se queda con $20.000: ya no llega al monto, así que lo descontado se resta una sola vez. "
                  "El renglón sale solo cuando se pierde el descuento; si lo que se queda todavía llega, no aparece y se devuelve lo pagado. "
                  "El importe lo calcula el servidor cada vez que cambia lo elegido: mientras llega, «Se devuelve» dice «Calculando…» y el botón queda apagado. "
                  "En una devolución posterior de la misma venta ya no se resta nada. La nota de crédito, si sale, es por este importe."))
    m = m_devolucion("1.291", "Hoy 10:35 · $31.250", V136, der, "Devolver $11.250")
    return P("Devolución · menos el descuento que ya no corresponde", 1536, con_modal(1536, m))


VSIN = [("1", "Chicle Beldent menta", "$665", "1"), ("2", "Coca-Cola 2,25 L", "$0", "0"), ("2", "Yerba Playadito 1 kg", "$0", "0"), ("3", "Leche La Serenísima 1 L", "$0", "0"), ("1", "Pan lactal Fargo blanco", "$0", "0")]
assert 700000 + 930000 + 555000 + 320000 + 447000 + 70000 == 3022000 and desc(930000 + 555000 + 320000 + 447000 + 70000, 500) == 116100 and 3022000 - 116100 - (3022000 - 70000) < 0


def devolucion_sin_plata(_):
    der = (se_devuelve("—")
           + f'<div role="alert">{aviso("err", "Con esto no queda plata para devolver:", "devolvé más o hacé la devolución total.")}</div>'
           + anot("Devuelve un chicle de $700: con lo que se queda ya no llega a $30.000 y pierde $1.161 de descuento, más de lo que trae. "
                  "No se devuelve $0 ni se le cobra la diferencia: el aviso va en rojo, «Se devuelve» queda con una raya y el botón apagado, sin importe. "
                  "Se va al elegir más productos. Si igual se manda, el servidor contesta la misma frase y no registra nada."))
    m = m_devolucion("1.292", "Hoy 11:12 · $29.059", VSIN, der, "Devolver", apagado=True)
    return P("Devolución · no queda plata para devolver", 1536, con_modal(1536, m))


def devolucion_error(_):
    der = (se_devuelve("—")
           + f'<div role="alert">{aviso("err", "No se pudo calcular cuánto devolver.", "", "Probar de nuevo")}</div>'
           + anot("Falló la cuenta del servidor (sin respuesta o error): no se muestra un importe viejo ni uno calculado en la pantalla. "
                  "«Probar de nuevo» repite la cuenta con lo elegido; cambiar lo elegido también. El botón de devolver queda apagado hasta tener el importe. "
                  "Mientras calcula: «Se devuelve» dice «Calculando…», sin aviso."))
    m = m_devolucion("1.291", "Hoy 10:35 · $31.250", V136, der, "Devolver", apagado=True)
    return P("Devolución · no se pudo calcular el importe", 1536, con_modal(1536, m))


# ------------------------------------------------------------------ 5 · papel: ticket, cartel, lista y WhatsApp
COLS = 42


def dos(izq, der_=""):
    return izq + " " * (COLS - len(izq) - len(der_)) + der_


def impreso(c):
    s = pesos(abs(c))
    if "," not in s:
        s += ",00"
    return ("-" if c < 0 else "") + s


def ticket_impreso(_):
    raya = "-" * COLS
    lin = [dos("Ticket Nº 1293", "01/01/2027 12:14"), "Operador: Ana", raya]
    for c, n, det, p, _, r, _ in TK:
        lin.append(n)
        if "kg" in c:
            lin.append(dos(f"  {c} x {impreso(int(det.split()[0].replace('$', '').replace('.', '')) * 100)}/kg", impreso(p)))
        else:
            lin.append(dos(f"  {c} x {impreso(p // int(c))}", impreso(p)))
    lin += ["Descuento 5 % por llevar", dos(f"$30.000 o más, sobre {pesos(T_BASE)}", impreso(-T_DESC)), raya]
    cuerpo = "\n".join(lin)
    pagos = "\n".join([dos("Efectivo", "$31.000,00"), dos("Vuelto", impreso(3100000 - T_PAGA)), raya])
    mono = 'font-family: ui-monospace, DejaVu Sans Mono, Liberation Mono, monospace; font-size: 20px; line-height: 1.4; white-space: pre; margin: 0'
    c = (f'<div style="{PAPEL}; display: flex; flex-direction: column; align-items: center">'
         f'<pre style="{mono}; text-align: center"><b>EL MOLINO</b>\nAv. San Martín 1420\nTel. 11 5555-0100\n{raya}</pre>'
         f'<pre style="{mono}; text-align: left">{cuerpo}</pre>'
         f'<pre style="{mono}; text-align: left; font-weight: 700; transform: scaleY(2); margin: 14px 0">{dos("TOTAL", impreso(T_PAGA))}</pre>'
         f'<pre style="{mono}; text-align: left">{pagos}</pre>'
         f'<pre style="{mono}; text-align: center">Documento no válido como factura\n¡Gracias por su compra!</pre></div>')
    return papel("Ticket con el descuento por monto · 80 mm (42 columnas)", c, 985)


def cartel_80(_):
    c = (f'<div style="{PAPEL}">'
         f'<div style="font-size: 40px; font-weight: 900; letter-spacing: .1em">OFERTA</div>{RAYA}'
         f'<div style="font-size: 190px; font-weight: 900; letter-spacing: -0.04em; line-height: 1">5 %</div>'
         f'<div style="font-size: 76px; font-weight: 900; letter-spacing: -0.02em; line-height: 1">MENOS</div>'
         f'<div style="font-size: 44px; font-weight: 900; letter-spacing: -0.02em; line-height: 1.1; margin-top: 14px; white-space: nowrap">llevando $30.000 o más</div>'
         f'<div style="font-size: 32px; font-weight: 700; margin-top: 8px">en productos participantes</div>{RAYA}'
         f'<div style="font-size: 32px; font-weight: 800">Hasta el 10/01/2027</div></div>')
    return papel("Cartel del descuento por monto · 80 mm (576 puntos)", c, 580)


def cartel_a4(_):
    raya = '<div style="flex: none; height: 3px; background: #000"></div>'
    c = (f'<div style="width: 794px; height: 1123px; background: #fff; color: #000; font-family: Inter, sans-serif; text-align: center; padding: 38px; line-height: 1.1; font-variant-numeric: tabular-nums; display: flex; flex-direction: column">'
         f'<div style="flex: none; height: 92px; background: #000; color: #fff; font-size: 64px; font-weight: 900; letter-spacing: .12em; display: flex; align-items: center; justify-content: center">OFERTA</div>'
         f'<div style="flex: 1; min-height: 0; display: flex; flex-direction: column; justify-content: center">'
         f'<div style="font-size: 296px; font-weight: 900; letter-spacing: -0.05em; line-height: 1; white-space: nowrap">5 %</div>'
         f'<div style="font-size: 132px; font-weight: 900; letter-spacing: -0.02em; line-height: 1">MENOS</div>'
         f'<div style="font-size: 58px; font-weight: 900; letter-spacing: -0.02em; margin-top: 30px; white-space: nowrap">llevando $30.000 o más</div>'
         f'<div style="font-size: 48px; font-weight: 700; margin-top: 14px">en productos participantes</div></div>{raya}'
         f'<div style="flex: none; font-size: 48px; font-weight: 800; padding-top: 26px">Hasta el 10/01/2027</div></div>')
    return page("Cartel del descuento por monto · A4 vertical (210 × 297 mm)", 794, c, "#fff", "#000", h=1123)


def cartel_a4_x2(_):
    """A4 de a 2: el cartel apaisado dos veces, con la línea de corte. Alturas en mm, como en el molde de la oferta por categoría."""
    f = 794 / 297

    def t(y, txt, s, peso, ls="0"):
        px = s * f
        return (f'<div style="position: absolute; left: {10 * f:.1f}px; right: {10 * f:.1f}px; top: {y * f - 0.8635 * px:.1f}px; font-size: {px:.1f}px; font-weight: {peso}; '
                f'letter-spacing: {ls}; line-height: 1; white-space: nowrap">{txt}</div>')

    medio = (f'<div style="position: relative; flex: none; width: 794px; height: 561.5px; overflow: hidden">'
             f'<div style="position: absolute; left: {10 * f:.1f}px; top: {10 * f:.1f}px; width: {277 * f:.1f}px; height: {22 * f:.1f}px; background: #000; color: #fff; font-size: {16 * f:.1f}px; font-weight: 900; letter-spacing: .12em; '
             f'display: flex; align-items: center; justify-content: center">OFERTA</div>'
             + t(100, "5 %", 70, 900, "-0.05em") + t(128, "MENOS", 26, 900, "-0.02em") + t(152, "llevando $30.000 o más", 16, 900, "-0.02em") + t(170, "en productos participantes", 11, 700)
             + f'<div style="position: absolute; left: {10 * f:.1f}px; top: {183 * f - 1:.1f}px; width: {277 * f:.1f}px; height: 2px; background: #000"></div>'
             + t(197, "Hasta el 10/01/2027", 10, 800) + '</div>')
    corte = '<div aria-hidden="true" style="position: absolute; left: 0; right: 0; top: 561px; height: 1px; background: repeating-linear-gradient(90deg, #000 0 8px, transparent 8px 16px)"></div>'
    c = (f'<div style="position: relative; width: 794px; height: 1123px; background: #fff; color: #000; font-family: Inter, sans-serif; text-align: center; font-variant-numeric: tabular-nums; display: flex; flex-direction: column">'
         f'{medio}{medio}{corte}</div>')
    return page("Cartel del descuento por monto · A4 de a 2 por hoja (210 × 297 mm)", 794, c, "#fff", "#000", h=1123)


def lista_impresa(_):
    def renglon_(nombre, izq, precio):
        return (f'<div style="padding: 10px 0 12px; border-bottom: 4px solid #000; text-align: left"><div style="font-size: 36px; font-weight: 800; line-height: 1.1">{nombre}</div>'
                f'<div style="display: flex; align-items: baseline; gap: 12px"><span style="flex: 1; font-size: 27px; font-weight: 500">{izq}</span><span style="font-size: 104px; font-weight: 900; letter-spacing: -0.04em; line-height: 1">{precio}</span></div></div>')
    monto_ = ('<div style="padding: 10px 0 12px; border-bottom: 4px solid #000; text-align: left"><div style="font-size: 36px; font-weight: 800; line-height: 1.1">Llevando $30.000 o más</div>'
              '<div style="font-size: 27px; font-weight: 500">en productos participantes</div>'
              '<div style="display: flex; align-items: baseline; justify-content: flex-end; gap: 14px"><span style="font-size: 104px; font-weight: 900; letter-spacing: -0.04em; line-height: 1">5 %</span>'
              '<span style="font-size: 44px; font-weight: 900">menos</span></div></div>')
    c = (f'<div style="{PAPEL.replace("padding: 20px 20px 28px", "padding: 0 0 0")}">'
         f'<div style="background: #000; color: #fff; padding: 18px 0 16px"><div style="font-size: 104px; font-weight: 900; letter-spacing: .06em; line-height: 1">OFERTAS</div><div style="font-size: 28px; font-weight: 700; margin-top: 4px">EL MOLINO · 15/12 AL 10/01</div></div>'
         f'<div style="padding: 0 16px">' + renglon_("Coca-Cola 2,25 L", "<s>antes $3.950</s>", "$3.500") + monto_ + renglon_("2 × Yerba Playadito 1 kg", "<s>antes $9.300</s>", "$8.400")
         + '<div style="font-size: 24px; font-weight: 500; padding: 10px 0">Precios por kilo o litro en la góndola de cada producto.</div></div>'
         '<div style="background: #000; color: #fff; font-size: 36px; font-weight: 900; letter-spacing: .04em; padding: 12px 0">HASTA AGOTAR STOCK</div></div>')
    return papel("Lista de ofertas con un descuento por monto · 80 mm (576 puntos)", c, 902)


def whatsapp(_):
    coca = (f'<div style="display: flex; align-items: baseline; gap: 8px; width: 100%; padding: 5px 0; border-top: 1px solid #2B4A78"><span style="flex: 1; min-width: 0; text-align: left"><b style="display: block; font-size: 13.5px; {NW}">Coca-Cola 2,25 L</b>'
            f'<span style="font-size: 12px; text-decoration: line-through; color: #D7E0EE">$3.950</span></span><b style="font-size: 26px; font-weight: 900; letter-spacing: -0.02em; color: {YEL}; white-space: nowrap">$3.500</b></div>')
    mon = (f'<div style="display: flex; align-items: baseline; gap: 8px; width: 100%; padding: 5px 0; border-top: 1px solid #2B4A78"><span style="flex: 1; min-width: 0; text-align: left"><b style="display: block; font-size: 13.5px; line-height: 1.25">Llevando $30.000 o más</b>'
           f'<span style="font-size: 12px; color: #D7E0EE">en productos participantes</span></span><b style="font-size: 19px; font-weight: 900; letter-spacing: -0.02em; white-space: nowrap">5 % menos</b></div>')
    prev = (f'<div style="width: 290px; height: 290px; flex: none; box-sizing: border-box; background: {NAVY}; border-radius: 8px; color: #fff; display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 6px; text-align: center; padding: 16px 18px"><span style="background: #fff; color: {NAVY2}; font-weight: 900; font-size: 13.5px; padding: 3px 12px; border-radius: 4px">OFERTAS DE LA SEMANA</span>'
            f'{coca}{mon}<span style="font-size: 12px; color: #D7E0EE">Hasta el 31/12 · El Molino</span></div>')
    eleg = "".join(f'<div style="display: flex; align-items: center; min-height: 34px; {ROW}">{check(n, on)}</div>' for n, on in (("Coca-Cola 2,25 L a $3.500", True), (TITM, True), ("2 × Yerba Playadito 1 kg", False), ("Fernet + Coca", False)))
    txt = ("🛒 ¡Ofertas de la semana en El Molino!<br>• Coca-Cola 2,25 L a <b>$3.500</b><br>• <b>5 % menos</b> llevando $30.000 o más, en productos participantes"
           "<br>Hasta el 31/12 o hasta agotar stock.<br>📍 Av. San Martín 1420")
    lab = lambda t, r="": f'<div style="display: flex; align-items: center; gap: 8px; font-size: 12px; font-weight: 600; color: {INK2}; margin-bottom: 3px"><span style="flex: 1">{t}</span>{r}</div>'
    m = modal("Publicar en WhatsApp", f'<div style="display: flex; gap: 16px"><div style="flex: none; width: 230px">{lab("Ofertas de la pieza · 2 de 4")}{eleg}<div style="font-size: 12px; color: {INK2}; margin-top: 6px">Solo las vigentes. Hasta 6 por pieza.</div></div>{prev}'
              f'<div style="flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 10px"><div>{lab("Formato")}{seg_c(["Posteo (cuadrado)", "Estado (vertical)"], 0, True)}</div>'
              f'<div>{lab("Texto", f"<span style=&quot;font-weight: 500&quot;>IA: 3 de 30 hoy</span>")}<div style="border: 1px solid {BORDE}; border-radius: 6px; padding: 8px 10px; font-size: 13.5px; line-height: 1.5">{txt}</div></div>'
              + fila(btn("Proponer el texto con IA", "sec", None, 32), f'<span style="flex: 1; font-size: 12px; color: {INK2}; line-height: 1.35">Pide el PIN del Dueño. Cada pedido cuenta en el cupo del día.</span>', al="center") + '</div></div>'
              + anot("El descuento por monto ocupa un renglón de la pieza: «Llevando $30.000 o más», «en productos participantes» y «5 % menos», sin precios ni tachado; el amarillo sigue siendo solo el primer precio de la pieza. "
                     "Solo en la pieza, «5 % menos» va grande y en amarillo. En el texto: «• 5 % menos llevando $30.000 o más, en productos participantes», con el porcentaje en negrita. "
                     "Una oferta sin productos no se puede elegir."),
              f'<span style="font-size: 12.5px; color: {INK2}">El sistema no manda nada solo: vos lo pegás en WhatsApp.</span>' + SP + btn("Copiar la imagen", "sec") + btn("Copiar el texto", "sec") + btn("Abrir WhatsApp Web", "pri"), 980)
    return lam("Publicar un descuento por monto en WhatsApp", izquierda_m("ventas", lista=afuera_m(BASE_M, barra=(0, 40)), cuenta=CUENTA, arriba=CON_VENTAS) + derecha(conviene_m(), le_fue_m()), m)


LAMINAS = [("P-Oferta-monto-nueva-1920", nueva), ("P-Oferta-monto-errores-1920", errores), ("P-Oferta-monto-borrador-sin-ejemplo-1920", borrador),
           ("P-Oferta-monto-con-ventas-1920", con_ventas), ("P-Oferta-monto-terminada-1920", terminada),
           ("P-Oferta-monto-ninguno-afuera-1920", ninguno_afuera), ("P-Oferta-monto-ninguno-participa-1920", ninguno_participa),
           ("P-Oferta-monto-sumarlo-1920", sumarlo), ("P-Oferta-monto-lista-larga-1920", lista_larga),
           ("C-Venta-descuento-a-mano-gana-1920", caja_mano_gana), ("C-Venta-descuento-a-mano-en-pausa-1920", caja_en_pausa),
           ("C-Descuento-no-suma-por-monto-1920", caja_previa_no_suma), ("C-Descuento-pagaria-mas-1920", caja_previa_rechazada),
           ("C-Devolucion-descuento-perdido-1920", devolucion_perdido), ("C-Devolucion-monto-sin-plata-1920", devolucion_sin_plata), ("C-Devolucion-monto-error-1920", devolucion_error),
           ("P-Ticket-descuento-por-monto-80mm", ticket_impreso), ("P-Cartel-monto-80mm", cartel_80), ("P-Cartel-monto-A4", cartel_a4), ("P-Cartel-monto-A4-de-a-2", cartel_a4_x2),
           ("P-Lista-ofertas-monto-80mm", lista_impresa), ("P-WhatsApp-monto-1920", whatsapp)]

if __name__ == "__main__":
    solo = set(sys.argv[1:])
    hechas = []
    for nombre, fn in LAMINAS:
        if solo and nombre not in solo:
            continue
        ruta = os.path.join(AQUI, "project", f"{nombre}.dc.html")
        assert nombre not in ("P-Oferta-monto-1920", "C-Venta-descuento-por-monto-1920", "C-Venta-falta-para-descuento-1920")     # las aprobadas no se pisan
        html = fn(1920).replace("</title>", " · descuento por monto, estados que faltaban · 2027-01-01</title>", 1)
        open(ruta, "w", encoding="utf-8").write(html)
        hechas.append(nombre)
    print(len(hechas), "láminas:", " ".join(hechas))
