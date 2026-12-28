"""Tanda 3e · Compras, proveedores, boletas y listas con IA, reposición."""
from gestion import *
from productos import SUCIO, bigw, APAG

TC = ["Compras", "Reposición", "Pedidos · 2", "Pagos · 3", "Listas de precios", "Proveedores · 12"]
Z_ = "Compras"


def tc(i, right=None):
    return tabs(TC, i, right if right is not None else btn("Leer una boleta", "sec", "image", 34) + btn("Cargar una compra", "pri", "plus", 34))


def card(n, t, d="", k="ok", accion=""):
    return f'<div style="flex: 1; border: 1px solid {LINE}; border-radius: 8px; background: #fff; padding: 10px 14px; display: flex; align-items: center; gap: 10px"><div style="flex: 1"><div style="font-size: 12.5px; font-weight: 700; color: {INK2}">{t}</div><div style="display: flex; align-items: baseline; gap: 8px"><span style="font-size: 28px; font-weight: 900; letter-spacing: -0.02em">{n}</span>{estado(d, k) if d else ""}</div></div>{accion}</div>'


CO = [("22/12", "Distribuidora Sur", "A 0002-00018764", estado("Queda a pagar · vence 29/12", "at"), "$237.097,20"), ("20/12", "La Serenísima", "A 0014-00231008", estado("Pagada"), "$96.450"), ("19/12", "Frigorífico Paladini", "A 0003-00045121", estado("Queda a pagar · vence 30/12", "at"), "$212.900"),
      ("18/12", "Verdulería Mayorista Central", "sin factura", estado("Pagada"), "$58.000"), ("15/12", "Distribuidora Sur", "A 0002-00018611", estado("Vencida hace 2 días", "err"), "$48.000"), ("12/12", "Panificadora Fargo", "A 0007-00090233", estado("Pagada"), "$41.700"), ("10/12", "Arcor Distribución", "A 0021-00310442", estado("Anulada", "off"), "$73.200"),
      ("08/12", "Distribuidora Sur", "A 0002-00018490", estado("Pagada"), "$201.150"), ("06/12", "La Serenísima", "A 0014-00230417", estado("Pagada"), "$88.900"), ("05/12", "Frigorífico Paladini", "A 0003-00044870", estado("Pagada"), "$187.300"),
      ("03/12", "Mayorista Norte", "A 0009-00102233", estado("Pagada"), "$64.250"), ("01/12", "Distribuidora Sur", "A 0002-00018377", estado("Pagada"), "$176.800"), ("01/12", "Verdulería Mayorista Central", "sin factura", estado("Pagada"), "$52.000")]


def lista(_):
    cards = f'<div style="flex: none; display: flex; gap: 12px">{card("$767.347,20", "Comprado este mes")}{card("$497.997,20", "Por pagar", "1 vencida", "err", btn("Ver pagos", "sec", None, 30))}{card("18", "Productos para reponer", "", "ok", btn("Ver qué reponer", "sec", None, 30))}</div>'
    t = tabla([("Fecha", 60, "l"), ("Proveedor", None, "l"), ("Factura", 170, "l"), ("Pago", 240, "l"), ("Total", 100, "r")], [list(r) for r in CO], 0, 40, "Compras")
    return G("Lista de compras", Z_, "Compras", tc(0), cards + panel(fila(buscar("Buscar por proveedor o número de factura"), sel("", "Este mes", w=160), sel("", "Todos los proveedores", w=220), al="center") + t
             + nota("Enter o doble clic abre la compra. Vacío: «No hay compras en este período.»")), col=True)


LIN = [("Coca-Cola 2,25 L", "Pack de 6", "8", "48 u.", "$2.480", "", "$119.040"), ("Fanta 1,5 L", "Pack de 6", "4", "24 u.", "$1.980", estado("Subió 15 %", "at"), "$47.520"), ("Agua Villavicencio 2 L", "Pack de 6", "2", "12 u.", "$1.020", "", "$12.240"),
       ("Sprite 500 ml", "Unidad", "12", "12 u.", "$1.210", estado("Margen bajo: 13 %", "err"), "$14.520")]


def cargar_c(repetida=False):
    t = tabla([("Producto", None, "l"), ("Viene en", 84, "l"), ("Cantidad", 64, "r"), ("Son", 50, "r"), ("Costo por unidad", 112, "r"), ("IVA", 84, "l"), ("", 136, "l"), ("Importe", 84, "r"), ("", 30, "r")],
              [[n, p, f"<b>{c}</b>", u, co, f'<span style="display: inline-flex; align-items: center; gap: 4px; border: 1px solid #8793A3; border-radius: 6px; height: 28px; padding: 0 6px">{"10,5 %" if "Agua" in n else "21 %"}{icon("down", 13)}</span>', av, f"<b>{im}</b>", ibtn("Quitar renglón", "x")] for n, p, c, u, co, av, im in LIN], 1, 40, "Renglones")
    sug = aviso("at", "Fanta 1,5 L subió 15 % (de $1.720 a $1.980).", "Para mantener tu margen, el precio sugerido es $3.350 (hoy $2.900).", "Ver después de guardar")
    izq = panel((aviso("err", "Ya cargaste la factura A 0002-00018764 de Distribuidora Sur.", "Fue el 22/12 por $237.097,20.", "Abrir esa compra") if repetida else aviso("info", "Borrador guardado solo.", "Si cerrás, lo encontrás acá cuando vuelvas."))
                + fila(sel("Proveedor", "Distribuidora Sur", flex="1.6"), field("N.º de factura", "A 0002-00018764", fid="cf"), field("Fecha", "22/12/2026", fid="cd"), sel("Es por el pedido", "Pedido del 19/12", flex="1.2"))
                + sec("Productos") + fila(buscar("Escaneá o buscá un producto para sumarlo", "", True), btn("Producto nuevo", "sec", "plus", 36), al="center") + t + sug
                + nota("Cada renglón se carga por unidad o por pack; el costo por unidad se calcula solo."), flex="1", title="Cargar una compra", right=btn("Descartar", "sec", None, 32))
    der = panel(sec("Impuestos de la boleta") + fila(sel("Los costos de la boleta", "Falta sumar impuestos")) + fila(sel("IVA", "21 %"), field("Otros impuestos", "1,645", suffix="%", fid="pp")) + check("Recordar para Distribuidora Sur", True, "y la próxima boleta arranca así") + kv([("Subtotal", "$193.320"), ("IVA 21 %", "$40.597,20"), ("Otros impuestos 1,645 %", "$3.180"), ("Total de la boleta", "$237.097,20")], True)
                + sec("Pago") + radio("Ya la pagué", False) + radio("Queda a pagar", True) + fila(field("Vence", "29/12/2026", fid="cv"))
                + nota("«Queda a pagar» la anota en Pagos. «Ya la pagué» no mueve la caja: si salió del cajón, usá «Pago a proveedor».") + SP
                + fila(btn("Guardar la compra", "pri", "check", 40, "flex: 1; justify-content: center" + ("; " + APAG if repetida else ""))) + nota("Guardar suma el stock y actualiza los costos. Los precios de venta no cambian solos."), w=380, title="Totales y pago")
    return izq + der


def cargar(_): return G("Cargar una compra", Z_, "Compras", tc(0, btn("Volver a la lista", "sec", None, 34)), cargar_c())
def cargar_rep(_): return G("Factura repetida", Z_, "Compras", tc(0, btn("Volver a la lista", "sec", None, 34)), cargar_c(True))


def detalle(_):
    pr = tabla([("", 22, "l"), ("Producto", None, "l"), ("Costo", 150, "l"), ("Precio hoy", 90, "r"), ("Sugerido", 90, "r"), ("Margen", 110, "l")],
               [[cb(True), "Fanta 1,5 L", "$1.720 → $1.980", "$2.900", "<b>$3.350</b>", "21 % → 30 %"], [cb(True), "Sprite 500 ml", "$1.150 → $1.210", "$1.400", "<b>$1.950</b>", "13 % → 33 %"], [cb(False), "Coca-Cola 2,25 L · grupo de 3", "$2.480 (igual)", "$3.950", "—", "31,6 %"]], 0, 40, "Precios para revisar")
    li = tabla([("Producto", None, "l"), ("Pediste", 80, "r"), ("Llegó", 150, "l"), ("Costo por unidad", 120, "r"), ("Importe", 100, "r")], [[n, "36 u." if i == 1 else u, estado(u + " · faltan 12", "at") if i == 1 else u, co, im] for i, (n, p, c, u, co, av, im) in enumerate(LIN)], None, 36, "Renglones")
    izq = panel(sec("Precios para revisar · 2") + pr + aviso("at", "Con el costo nuevo, la oferta «Fanta a $2.700» queda bajo tu margen mínimo.", "", "Ver la oferta")
                + fila(nota("Se aplican todos los marcados o ninguno. Van a la cola de etiquetas."), SP, btn("Dejar los precios como están", "sec", None, 34), btn("Aplicar 2 precios", "pri", "check", 34), al="center")
                + sec("Lo que llegó, contra el pedido del 19/12") + li, title="Distribuidora Sur · A 0002-00018764", right=estado("Queda a pagar · vence 29/12", "at") + btn("Corregir", "sec", None, 32) + btn("Anular", "danger", None, 32))
    der = panel(kv([("Fecha", "22/12/2026"), ("Cargada por", "Carlos · 22/12 17:40"), ("Subtotal", "$193.320"), ("IVA 21 %", "$40.597,20"), ("Percepciones", "$3.180"), ("Total", "$237.097,20")], True) + fila(btn("Anotar el pago", "sec", None, 36, "flex: 1; justify-content: center"))
                + nota("Anular pide confirmar, resta el stock y queda registrado. Una compra anulada se ve gris con «Anulada el 22/12 por Carlos».") , w=360, title="Resumen")
    return G("Detalle de compra", Z_, "Compras", tc(0, btn("Volver a la lista", "sec", None, 34)), izq + der)


# ---------- Boletas con IA
def boleta_img(h=420, t="boleta-22-12.jpg"):
    lines = "".join(f'<span style="height: 6px; width: {w}%; background: #C9CED6; border-radius: 2px"></span>' for w in (60, 40, 85, 80, 78, 82, 70, 76, 50, 30))
    return f'<div aria-label="Foto de la boleta" style="flex: none; height: {h}px; background: {BG}; border: 1px solid {LINE}; border-radius: 6px; display: flex; align-items: center; justify-content: center"><div style="width: 62%; height: 86%; background: #fff; border: 1px solid #C9CED6; padding: 18px 14px; display: flex; flex-direction: column; gap: 12px"><b style="font-size: 11px; color: {INK2}">{t}</b>{lines}</div></div>'


def boleta_subir(_):
    drop = f'<div style="flex: 1; border: 2px dashed {BORDE}; border-radius: 8px; display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 10px; text-align: center"><span style="color: {INK2}">{icon("image", 40)}</span><b style="font-size: 17px">Arrastrá la foto de la boleta</b><span style="font-size: 13.5px; color: {INK2}">JPG o PNG. Que se lean bien los renglones y el total.</span><div style="display: flex; gap: 8px">{btn("Elegir un archivo", "pri", None, 36)}{btn("Sacar con la cámara", "sec", None, 36)}</div></div>'
    der = panel(kv([("Lecturas de hoy", "3 de 20"), ("Última lectura", "hoy 10:12 · Paladini")]) + aviso("info", "La foto se manda a Gemini para leerla.", "Solo cuando tocás «Leer la boleta».")
                + sec("Si no se puede leer") + aviso("off", "La IA está apagada.", "Prendela en Configuración › Asistente e IA.", "Cargar a mano") + aviso("off", "Sin internet no se puede leer la boleta.", "", "Cargar a mano") + aviso("at", "Llegaste al tope de 20 lecturas de hoy.", "Mañana se renueva.", "Cargar a mano")
                + aviso("at", "Esta foto ya la leíste hoy a las 10:12.", "", "Abrir esa lectura") + nota("De estos avisos sale solo el que corresponda, en lugar del recuadro de la izquierda."), w=460, title="Lecturas")
    return G("Leer una boleta", Z_, "Compras", tc(0, btn("Volver a la lista", "sec", None, 34)), panel(drop, title="Leer una boleta con IA") + der)


def boleta_leyendo(_):
    c = f'<div style="flex: 1; display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 10px; text-align: center"><span style="color: {NAVY}">{icon("pause", 40)}</span><b style="font-size: 20px">Leyendo la boleta…</b><span style="font-size: 13.5px; color: {INK2}">Puede tardar hasta 45 segundos. Podés seguir usando el sistema: te avisamos cuando esté.</span><div role="progressbar" aria-valuenow="40" style="width: 320px; height: 8px; background: {LINE}; border-radius: 4px; overflow: hidden"><div style="width: 40%; height: 100%; background: {NAVY}"></div></div><span style="font-size: 12.5px; color: {INK2}">18 segundos</span>{btn("Cancelar y cargar a mano", "sec", None, 34)}</div>'
    return G("Leyendo la boleta", Z_, "Compras", tc(0, btn("Volver a la lista", "sec", None, 34)), panel(boleta_img(660), w=460, title="La foto") + panel(c, title="Leer una boleta con IA"))


def boleta_revisar(_):
    rows = [["COCA COLA 2.25 X6", "Coca-Cola 2,25 L", "8 packs · 48 u.", "$2.480", estado("Seguro")], ["FANTA 1.5 X6", "Fanta 1,5 L", "4 packs · 24 u.", "$1.980", estado("Seguro")], ["AGUA VILLAV 2L X6", "Agua Villavicencio 2 L", "2 packs · 12 u.", "$1.020", estado("Seguro")],
            ["SPRITE 500 X12", sel("", "Sprite 500 ml"), "1 pack · 12 u.", "$1.210", estado("Dudoso: 2 productos parecidos", "at")], ["CEPITA NJA 1L", btn("Elegir el producto", "sec", None, 30), "6 u.", "$1.540", estado("No lo encontramos", "err")], ["BONIF. VOLUMEN", f'<span style="color: {INK2}">No es un producto</span>', "—", "−$4.200", estado("Se toma como descuento", "info")]]
    t = tabla([("Dice la boleta", 190, "l"), ("Producto", None, "l"), ("Cantidad", 130, "l"), ("Costo unidad", 100, "r"), ("", 230, "l")], rows, 3, 42, "Revisión")
    der = panel(aviso("at", "Revisá 2 renglones antes de guardar.", "Los demás se leyeron bien.") + fila(sel("Proveedor", "Distribuidora Sur", flex="1.5"), field("N.º de factura", "A 0002-00018764", fid="bf"), field("Fecha", "22/12/2026", fid="bd")) + t
                + fila(kv([("Total leído en la boleta", "$237.097,20"), ("Suma de los renglones", estado("$227.857,20 · no coincide: faltan $9.240", "at"))]), al="stretch")
                + nota("La diferencia es el renglón sin producto. Enter edita el renglón elegido. La lectura se guarda 24 horas; después: «Esta lectura venció. Leé la boleta de nuevo.»"),
                title="Revisá lo que se leyó", right=btn("Descartar", "sec", None, 32) + btn("Pasar a la compra", "pri", "check", 32))
    return G("Revisar la lectura", Z_, "Compras", tc(0, btn("Volver a la lista", "sec", None, 34)), panel(boleta_img(660), w=400, title="La foto") + der)


# ---------- Listas de corredores
def listas(_):
    cmp_ = [("Coca-Cola 2,25 L", [("Distribuidora Sur", "Pack de 6", "$2.480", "22/12", "", True), ("Mayorista Norte", "Pack de 6", "$2.610", "18/12", "+5,2 %", False), ("Corredor Gómez", "Pack de 12", "≈ $2.540", "02/11 · lista vieja", "+2,4 %", False)]),
            ("Yerba Playadito 1 kg", [("Mayorista Norte", "Caja de 10", "$3.350", "18/12", "", True), ("Distribuidora Sur", "Unidad", "$3.580", "22/12", "+6,9 %", False)]),
            ("Aceite Natura 900 ml", [("Corredor Gómez", "Caja de 12", "$2.390", "02/11 · lista vieja", "", True), ("Mayorista Norte", "Caja de 12", "$2.460", "18/12", "+2,9 %", False)])]
    out = ""
    for n, ops in cmp_:
        out += f'<div role="row" style="display: flex; align-items: center; gap: 10px; height: 32px; padding: 0 12px; background: {INFO}; font-weight: 700; {ROW}">{n}{SP}{btn("Sumar al pedido", "sec", "plus", 26)}</div>'
        for p, pr, c, v, d, best in ops:
            vieja = "vieja" in v
            out += (f'<div role="row" style="display: flex; align-items: center; gap: 10px; height: 34px; padding: 0 12px 0 28px; {ROW}"><span style="flex: 1">{p}</span><span style="width: 120px; color: {INK2}">{pr}</span><b style="width: 100px; text-align: right">{c}</b>'
                    f'<span style="width: 160px">{estado(v, "at") if vieja else v}</span><span style="width: 70px; text-align: right; color: {INK2}">{d}</span><span style="width: 90px">{estado("Mejor") if best else ""}</span></div>')
    hd = f'<div role="row" style="display: flex; gap: 10px; height: 26px; align-items: center; padding: 0 12px 0 28px; background: {NAVY}; color: #fff; font-size: 11.5px; font-weight: 700"><span style="flex: 1">Proveedor</span><span style="width: 120px">Viene en</span><span style="width: 100px; text-align: right">Por unidad</span><span style="width: 160px">Lista del</span><span style="width: 70px; text-align: right">Diferencia</span><span style="width: 90px"></span></div>'
    t = f'<div role="table" aria-label="Comparación" style="border: 1px solid {LINE}; border-radius: 6px; overflow: hidden; font-size: 13.5px">{hd}{out}</div>'
    ls = tabla([("Proveedor", None, "l"), ("Lista del", 80, "l"), ("Productos", 70, "r")], [["Distribuidora Sur", "22/12", "214"], ["Mayorista Norte", "18/12", "389"], ["Corredor Gómez", estado("02/11", "at"), "96"]], None, 36, "Listas cargadas")
    return G("Listas de precios", Z_, "Compras", tc(4, btn("Subir una lista", "pri", "plus", 34)), panel(fila(buscar("Buscar un producto"), filtros(["Todos", "Donde hay diferencia", "Los que compro"], 1), al="center", gap=12) + t
             + nota("Son precios de lista, no costos reales: tu costo cambia recién al cargar una compra. «≈» es un costo estimado, porque la lista no aclara el IVA. Una lista de más de 30 días se marca como vieja."), title="Quién vende más barato")
             + panel(ls + nota("Subí el PDF o la foto que te manda el corredor. Se lee con IA, con los mismos topes y avisos que las boletas.") + kv([("Lecturas de hoy", "1 de 5")]), w=380, title="Listas cargadas · 3"))


def lista_revisar(_):
    rows = [["COCA 2.25 PET X6", "Coca-Cola 2,25 L", "Pack de 6", "$15.660", "<b>$2.610</b>", estado("Seguro")], ["PLAYADITO 1K X10", "Yerba Playadito 1 kg", "Caja de 10", "$33.500", "<b>$3.350</b>", estado("Seguro")], ["NATURA 900 X12", "Aceite Natura 900 ml", "Caja de 12", "$29.520", "<b>$2.460</b>", estado("Seguro")],
            ["ARROZ GALLO ORO 1K", sel("", "Arroz Gallo Oro 1 kg"), "Caja de 10", "$18.900", "<b>$1.890</b>", estado("Dudoso", "at")], ["GALLET. SURTIDAS 400", btn("Elegir el producto", "sec", None, 30), "Caja de 24", "$52.800", "<b>$2.200</b>", estado("No lo tenés: se saltea", "off")]]
    t = tabla([("Dice la lista", 190, "l"), ("Producto", None, "l"), ("Viene en", 100, "l"), ("Precio", 80, "r"), ("Por unidad", 90, "r"), ("", 180, "l")], rows, 3, 42, "Revisión")
    return G("Revisar una lista", Z_, "Compras", tc(4, btn("Volver", "sec", None, 34)), panel(boleta_img(660, "lista-mayorista-norte.pdf · página 1 de 4"), w=400, title="La lista") + panel(fila(sel("Proveedor", "Mayorista Norte", flex="1.5"), field("Fecha de la lista", "18/12/2026", fid="lf"), sel("Los precios vienen", "Sin IVA"))
             + aviso("info", "Se leyeron 389 productos: 371 seguros, 12 para revisar y 6 que no tenés.", "") + t + nota("Guardar las cotizaciones no cambia tus costos ni tus precios."), title="Revisá lo que se leyó", right=btn("Descartar", "sec", None, 32) + btn("Guardar 383 cotizaciones", "pri", "check", 32)))


# ---------- Proveedores
PV = [("Distribuidora Sur", "Gaseosas, aguas y almacén", "$285.097,20", True), ("Frigorífico Paladini", "Fiambres", "$212.900", True), ("La Serenísima", "Lácteos", "", False), ("Mayorista Norte", "Almacén", "", False), ("Panificadora Fargo", "Panificados", "", False), ("Verdulería Mayorista Central", "Frutas y verduras", "", False), ("Arcor Distribución", "Golosinas y dulces", "", False), ("Corredor Gómez", "Almacén", "", False)]


def deuda(deu):
    if deu:
        return f'<span style="text-align: right"><b style="display: block">{deu}</b><span style="font-size: 11.5px; color: {AMB}; font-weight: 600">le debés</span></span>'
    return f'<span style="font-size: 12px; color: {INK2}">al día</span>'


def proveedores(_):
    l = "".join(f'<a href="#" style="display: flex; align-items: center; gap: 10px; height: 50px; padding: 0 12px; text-decoration: none; color: {INK}; {ROW}; {"background: " + SEL + "; box-shadow: inset 4px 0 0 " + NAVY if i == 0 else ""}"><span style="flex: 1; min-width: 0"><span style="display: block; font-weight: {700 if i == 0 else 600}; {NW}">{n}</span><span style="display: block; font-size: 11.5px; color: {INK2}; {NW}">{d}</span></span>{deuda(deu)}</a>' for i, (n, d, deu, _) in enumerate(PV))
    izq = f'<section aria-label="Proveedores" style="flex: none; width: 380px; background: {SURF}; border: 1px solid {LINE}; border-radius: 8px; display: flex; flex-direction: column; overflow: hidden"><div style="flex: none; padding: 10px; border-bottom: 1px solid {LINE}; display: flex">{buscar("Buscar un proveedor")}</div>{l}</section>'
    col = lambda *x: '<div style="flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 10px">' + "".join(x) + '</div>'
    datos = (sec("Datos") + fila(field("Nombre", "Distribuidora Sur", flex="1.6", fid="pn"), field("CUIT", "30-70812345-9", fid="pc")) + fila(field("Contacto", "Martín", fid="pv"), field("WhatsApp", "11 5555-0142", fid="pw"), field("Visita", "Martes y viernes", fid="pd"))
             + fila(sel("Sus precios vienen", "Sin IVA"), field("Pedido mínimo", "150.000", suffix="$", fid="pm")) + fila(field("Notas", "Entrega por la mañana. No trae Pepsi.", fid="po"))
             + sec("Lo que le comprás · 86 productos") + tabla([("Producto", None, "l"), ("Último costo", 100, "r"), ("Última compra", 110, "l")], [["Coca-Cola 2,25 L", "$2.480", "22/12"], ["Fanta 1,5 L", "$1.980", "22/12"], ["Agua Villavicencio 2 L", "$1.020", "22/12"], ["Sprite 500 ml", "$1.210", "22/12"], ["Levité pomelo 1,5 L", "$1.380", "15/12"], ["Schweppes tónica 1,5 L", "$1.790", "15/12"], ["Cepita naranja 1 L", "$1.540", "08/12"], ["Paso de los Toros 1,5 L", "$1.820", "08/12"], ["Aquarius pera 1,5 L", "$1.460", "01/12"]], None, 34, "Productos") + fila(btn("Ver los 86 productos", "sec", None, 30)))
    der = (sec("Cuánto le debés") + bigw("$285.097,20", "2 compras por pagar · 1 vencida") + sec("Últimas compras") + tabla([("Fecha", 60, "l"), ("Factura", None, "l"), ("Total", 100, "r")], [["22/12", "A 0002-00018764", "$237.097,20"], ["15/12", "A 0002-00018611", "$48.000"], ["08/12", "A 0002-00018490", "$201.150"], ["01/12", "A 0002-00018377", "$176.800"], ["24/11", "A 0002-00018266", "$158.400"], ["17/11", "A 0002-00018150", "$149.900"]], None, 34, "Compras")
           + kv([("Comprado este mes", "$486.247,20"), ("Comprado en noviembre", "$612.900")]) + nota("Vacío: «Todavía no cargaste proveedores.»") + SP + f'<div style="display: flex; align-items: center; gap: 10px; border-top: 1px solid {LINE}; padding-top: 8px"><span style="flex: 1; font-size: 12.5px; color: {INK2}">No borra sus compras.</span>{btn("Dar de baja el proveedor", "danger", None, 32)}</div>')
    ficha = panel(f'<div style="display: flex; gap: 14px; flex: 1; min-height: 0">{col(datos)}<div style="flex: none; width: 360px; display: flex; flex-direction: column; gap: 10px">{der}</div></div>', title="Distribuidora Sur",
                  right=btn("Armar un pedido", "sec", None, 32) + btn("Cargar una compra", "sec", None, 32) + SUCIO + btn("Guardar", "pri", "check", 32))
    return G("Proveedores", Z_, "Compras", tc(5, btn("Proveedor nuevo", "sec", "plus", 34)), izq + ficha)


# ---------- Reposición y pedidos
RE = [("Coca-Cola 2,25 L", "142 u.", "18 u.", "Pack de 6", "8 packs", True, "6"), ("Fanta 1,5 L", "61 u.", "5 u.", "Pack de 6", "4 packs", True, "6"), ("Agua Villavicencio 2 L", "48 u.", "9 u.", "Pack de 6", "2 packs", True, ""), ("Sprite 500 ml", "37 u.", "14 u.", "Pack de 12", "1 pack", True, ""), ("Levité pomelo 1,5 L", "22 u.", "11 u.", "Pack de 6", "—", False, ""), ("Schweppes tónica 1,5 L", "19 u.", "3 u.", "Pack de 6", "2 packs", True, "6"), ("Gatorade manzana 500 ml", "0 u.", "2 u.", "Pack de 6", "1 pack", True, "4")]


def reposicion(_):
    pl = tabla([("Proveedor", None, "l"), ("Para pedir", 80, "r")], [["Distribuidora Sur", "<b>7</b>"], ["Frigorífico Paladini", "4"], ["La Serenísima", "5"], ["Mayorista Norte", "3"], [estado("Sin proveedor", "at"), "2"]], 0, 40, "Proveedores")
    t = tabla([("", 22, "l"), ("Producto", None, "l"), ("Vendido en 30 días", 130, "r"), ("Quedan", 80, "r"), ("Mínimo", 70, "r"), ("Viene en", 100, "l"), ("Sugerido", 90, "r"), ("Pedir", 110, "l")],
              [[cb(o), n + (f' <span style="font-size: 12px; color: {INK2}">· sin ventas</span>' if v == "0 u." else ""), v, estado(q, "err") if mi and int(q.split()[0]) <= int(mi) else q, (mi + " u.") if mi else f'<span style="color: {INK2}">—</span>', p, f"<b>{s_}</b>", f'<span style="display: inline-flex; align-items: center; gap: 4px">{ibtn("Menos", "minus")}<b style="width: 22px; text-align: center">{s_.split()[0] if o else 0}</b>{ibtn("Más", "plus")}</span>'] for n, v, q, p, s_, o, mi in RE], 0, 42, "Reposición")
    return G("Reposición", Z_, "Compras", tc(1, sel("", "Según las ventas de 30 días", w=250)), panel(pl + nota("Los productos sin proveedor se asignan desde su ficha o desde acá."), w=340, title="Por proveedor")
             + panel(t + aviso("ok", "El pedido va por $221.400 y pasa el mínimo de Distribuidora Sur.", "El mínimo es $150.000.") + f'<div style="font-size: 12.5px; color: {INK2}; line-height: 1.4">Entran los que se vendieron y los que están en su mínimo o por debajo, aunque no se hayan vendido. El sugerido es lo mayor entre lo vendido y lo que falta para el mínimo. El mínimo se pone en la ficha del producto.</div>' + nota("«Sugerencias de la IA» suma lo que conviene pedir por la época o porque se vende junto, y explica por qué. Sin ventas: «Todavía no hay ventas suficientes para sugerir cuánto pedir.»"),
                     title="Distribuidora Sur · 7 productos para pedir", right=f'<span style="font-size: 12.5px; color: {INK2}">6 marcados · $221.400 estimado</span>' + btn("Sugerencias de la IA", "sec", None, 32) + btn("Armar el pedido", "pri", "check", 32)))


def pedidos_c(enviado=False):
    ps = [("Distribuidora Sur", "Borrador · hoy", "info", "$214.800"), ("Frigorífico Paladini", "Enviado el 20/12 · llega el 23/12", "info", "$205.000"), ("La Serenísima", "Recibido el 20/12", "ok", "$96.450"), ("Arcor Distribución", "Anulado el 10/12", "off", "$73.200")]
    si = 1 if enviado else 0
    l = "".join(f'<a href="#" style="display: flex; align-items: center; gap: 10px; height: 52px; padding: 0 12px; text-decoration: none; color: {INK}; {ROW}; {"background: " + SEL + "; box-shadow: inset 4px 0 0 " + NAVY if i == si else ""}"><span style="flex: 1; min-width: 0"><span style="display: block; font-weight: {700 if i == si else 600}; {NW}">{n}</span>{estado(e, k)}</span><b>{t}</b></a>' for i, (n, e, k, t) in enumerate(ps))
    izq = f'<section aria-label="Pedidos" style="flex: none; width: 330px; background: {SURF}; border: 1px solid {LINE}; border-radius: 8px; display: flex; flex-direction: column; overflow: hidden"><div style="flex: none; padding: 10px; border-bottom: 1px solid {LINE}">{filtros(["Todos", "Borradores", "Enviados", "Recibidos"], 0)}</div>{l}</section>'
    if enviado:
        t = tabla([("Producto", None, "l"), ("Pediste", 110, "l"), ("Último costo", 100, "r"), ("Estimado", 100, "r")], [["Jamón cocido Paladini", "2 piezas · 9 kg", "$9.800/kg", "$88.200"], ["Salame Milán Paladini", "6 u.", "$11.400", "$68.400"], ["Mortadela Paladini", "2 piezas · 8 kg", "$5.200/kg", "$41.600"], ["Queso de máquina", "1 pieza · 3 kg", "$2.267/kg", "$6.800"]], None, 40, "Pedido")
        der = panel(aviso("info", "Enviado el 20/12 por WhatsApp a Laura.", "Ya no se puede cambiar. Llega el martes 23/12.") + t + kv([("Total estimado", "$205.000")], True) + nota("«Llegó: cargar la compra» abre la compra con estos renglones ya puestos, para corregir lo que vino distinto. «Marcar recibido» lo cierra sin cargar compra."),
                    title="Frigorífico Paladini · pedido del 20/12", right=btn("Anular", "danger", None, 32) + btn("Marcar recibido", "sec", None, 32) + btn("Llegó: cargar la compra", "pri", "check", 32))
    else:
        t = tabla([("Producto", None, "l"), ("Cantidad", 100, "l"), ("Son", 50, "r"), ("Último costo", 90, "r"), ("Estimado", 80, "r"), ("", 30, "r")],
                  [[n, f'<span style="display: inline-flex; align-items: center; gap: 4px">{ibtn("Menos", "minus")}<b style="width: 22px; text-align: center">{c}</b>{ibtn("Más", "plus")}</span>', u, co, im, ibtn("Quitar", "x")] for n, c, u, co, im in (("Coca-Cola 2,25 L", 8, "48 u.", "$2.480", "$119.040"), ("Fanta 1,5 L", 4, "24 u.", "$1.980", "$47.520"), ("Agua Villavicencio 2 L", 2, "12 u.", "$1.020", "$12.240"), ("Sprite 500 ml", 1, "12 u.", "$1.210", "$14.520"), ("Schweppes tónica 1,5 L", 2, "12 u.", "$1.790", "$21.480"))], 0, 42, "Pedido")
        msg = "Hola Martín, te paso el pedido de El Molino:<br>• 8 packs Coca-Cola 2,25 L<br>• 4 packs Fanta 1,5 L<br>• 2 packs Agua Villavicencio 2 L<br>• 1 pack Sprite 500 ml<br>• 2 packs Schweppes tónica 1,5 L<br>Gracias."
        der = (panel(fila(buscar("Escaneá o buscá un producto para sumarlo"), al="center") + t + kv([("15 bultos · total estimado", "$214.800")], True) + nota("Se guarda solo mientras lo armás. El total es estimado con el último costo."), title="Distribuidora Sur · borrador", right=btn("Descartar", "danger", None, 32))
               + panel(f'<div style="border: 1px solid {LINE}; background: {BG}; border-radius: 6px; padding: 10px 12px; font-size: 13.5px; line-height: 1.55">{msg}</div>' + check("Incluir el último costo", False, "sin marcar, el pedido no lleva precios") + SP + fila(btn("Copiar el texto", "sec", None, 36, "flex: 1; justify-content: center"))
                       + fila(btn("Enviar por WhatsApp", "pri", None, 40, "flex: 1; justify-content: center")) + nota("Después de enviar no se edita. Sin teléfono cargado: «Este proveedor no tiene WhatsApp. Copiá el texto o cargale el número.»"), w=300, title="Así le llega"))
    return izq + der


def pedido(_): return G("Pedido en borrador", Z_, "Compras", tc(2, btn("Pedido nuevo", "sec", "plus", 34)), pedidos_c())
def pedido_env(_): return G("Pedido enviado", Z_, "Compras", tc(2, btn("Pedido nuevo", "sec", "plus", 34)), pedidos_c(True))


def pagos_c():
    def grupo(t, k, rows):
        r = "".join(f'<div role="row" style="display: flex; align-items: center; gap: 10px; height: 42px; padding: 0 12px; {ROW}"><span style="width: 90px">{v}</span><b style="flex: 1; min-width: 0; {NW}">{p}</b><span style="width: 220px; color: {INK2}; font-size: 12.5px; {NW}">{d}</span><b style="width: 100px; text-align: right">{m}</b><span style="width: 124px; display: flex; justify-content: flex-end">{btn("Marcar pagado", "sec", None, 30) if (v, p) == ("15/12", "Distribuidora Sur") else ""}</span></div>' for v, p, d, m in rows)
        return f'<div style="border: 1px solid {LINE}; border-radius: 6px; overflow: hidden"><div style="display: flex; align-items: center; height: 30px; padding: 0 12px; background: {INFO}; {ROW}">{estado(t, k)}</div>{r}</div>'
    izq = panel(grupo("Vencidos · $48.000", "err", [("15/12", "Distribuidora Sur", "Compra A 0002-00018611", "$48.000")]) + grupo("Vencen hoy · $35.000", "at", [("Hoy", "Alquiler del local", "Pago anotado a mano", "$35.000")])
                + grupo("En los próximos 7 días · $449.997,20", "info", [("29/12", "Distribuidora Sur", "Compra A 0002-00018764", "$237.097,20"), ("30/12", "Frigorífico Paladini", "Compra A 0003-00045121", "$212.900")])
                + grupo("Más adelante · $197.400", "t", [("05/01", "Luz · Edenor", "Pago anotado a mano", "$91.400"), ("10/01", "Contador", "Pago anotado a mano", "$62.000"), ("12/01", "Internet", "Pago anotado a mano", "$44.000")]) + nota("«Marcar pagado» aparece en el renglón elegido. Cierra el pago en la agenda y no mueve la caja. Si la plata sale del cajón, se registra en Caja con «Pago a proveedor»."),
                title="Lo que hay que pagar", right=f'<span style="font-size: 12.5px; color: {INK2}">En total $730.397,20</span>')
    der = (panel(tabla([("Llega", 70, "l"), ("Proveedor", None, "l"), ("Estimado", 90, "r")], [["23/12", "Frigorífico Paladini", "$205.000"]], None, 38, "Pedidos por llegar") + nota("Todavía no son deuda: se suman cuando cargás la compra."), title="Pedidos por llegar", flex="none")
           + panel(tabla([("Pagado", 60, "l"), ("A quién", None, "l"), ("Importe", 80, "r"), ("", 150, "r")], [["20/12", "La Serenísima", "$96.450", f'<span style="display: inline-flex; align-items: center; gap: 4px">{NUEVO}{btn("Deshacer", "sec", None, 28)}</span>'], ["18/12", "Verdulería Mayorista", "$58.000", ""], ["12/12", "Panificadora Fargo", "$41.700", ""], ["05/12", "Luz · Edenor", "$87.300", ""]], 0, 36, "Pagos cerrados") + fila(btn("Ver todos los pagos", "sec", None, 30)), title="Últimos pagados"))
    return izq + f'<div style="flex: none; width: 420px; display: flex; flex-direction: column; gap: 12px">{der}</div>'


def pagos(_): return G("Agenda de pagos", Z_, "Compras", tc(3, btn("Anotar un pago", "pri", "plus", 34)), pagos_c())
def pago_marcar(_):
    m1 = modal("Marcar como pagado", f'<span style="font-size: 14px"><b>Distribuidora Sur</b> · compra A 0002-00018611 · <b>$48.000</b></span>' 
               + aviso("info", "Esto no mueve la caja.", "Si la plata sale del cajón, registralo en Caja con «Pago a proveedor».") + nota("Si otro ya lo cerró: «Este pago ya lo marcó Carlos hoy a las 16:02.» Se puede anular: vuelve a la lista."), SP + btn("Volver", "sec") + btn("Marcar pagado", "pri", "check"), 460)
    m2 = modal("Anotar un pago", fila(sel("Proveedor", "Alquiler del local")) + fila(field("Concepto", "Alquiler de diciembre", fid="aq")) + fila(field("Importe", "35.000", suffix="$", fid="ai"), field("Vence", "22/12/2026", fid="av")) + fila(sel("Se repite", "Todos los meses"), f'<span style="height: 34px; display: flex; align-items: center">{NUEVO}</span>')
               + aviso("at", "Ya hay un pago igual anotado para el 22/12.", "¿Anotarlo de nuevo?"), SP + btn("Volver", "sec") + btn("Anotar", "pri", "check"), 400)
    return G("Marcar pagado y anotar", Z_, "Compras", tc(3, btn("Anotar un pago", "pri", "plus", 34)), pagos_c(), m1 + m2)


GRUPOS = [
    ("Compras", [("Compras", lista), ("Cargar-compra", cargar), ("Factura-repetida", cargar_rep), ("Detalle", detalle)]),
    ("Boletas y listas con IA", [("Boleta-subir", boleta_subir), ("Boleta-leyendo", boleta_leyendo), ("Boleta-revisar", boleta_revisar), ("Listas-de-precios", listas), ("Lista-revisar", lista_revisar)]),
    ("Proveedores, reposición, pedidos y pagos", [("Proveedores", proveedores), ("Reposicion", reposicion), ("Pedido-borrador", pedido), ("Pedido-enviado", pedido_env), ("Pagos", pagos), ("Pago-marcar-y-anotar", pago_marcar)]),
]
