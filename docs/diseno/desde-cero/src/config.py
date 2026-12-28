"""Tanda 3h · Asistente, configuración, primeros pasos y emparejar."""
from gestion import *
from productos import SUCIO

SECS = ["Local y equipos", "Caja y teclas", "Fiado, precios y stock", "Cuentas de cobro", "Facturación y tope", "Usuarios y PIN", "Copias de seguridad", "Asistente e IA", "Diagnóstico"]
MARCA = {3: ("1", "err"), 4: ("1", "at"), 6: ("1", "at")}


def sw(t, on=True, sub=""):
    k = f'background: {NAVY}; justify-content: flex-end' if on else f'background: #fff; border: 1.5px solid {BORDE}; justify-content: flex-start'
    dot = "#fff" if on else BORDE
    s = f'<div style="color: {INK2}; font-size: 12.5px">{sub}</div>' if sub else ""
    return (f'<label style="display: flex; align-items: center; gap: 10px; min-height: 36px"><span role="switch" aria-checked="{"true" if on else "false"}" style="flex: none; box-sizing: border-box; width: 38px; height: 22px; border-radius: 11px; display: flex; align-items: center; padding: 0 3px; {k}"><span style="width: 16px; height: 16px; border-radius: 8px; background: {dot}"></span></span>'
            f'<span style="flex: 1; min-width: 0"><span style="font-size: 13.5px; font-weight: 600">{t}</span> <span style="font-size: 12px; color: {INK2}">{"· Prendido" if on else "· Apagado"}</span>{s}</span></label>')


def subnav(i):
    out = ""
    for k, t in enumerate(SECS):
        st = f"background: {SEL}; box-shadow: inset 4px 0 0 {NAVY}; font-weight: 700" if k == i else "font-weight: 500"
        m = estado(*MARCA[k]) if k in MARCA else ""
        out += f'<a href="#" style="display: flex; align-items: center; gap: 8px; height: 38px; padding: 0 12px; border-radius: 6px; font-size: 13.5px; color: {INK}; text-decoration: none; {st}"><span style="flex: 1; {NW}">{t}</span>{m}</a>'
    return panel(f'<nav aria-label="Configuración" style="display: flex; flex-direction: column; gap: 2px">{out}</nav>{SP}' + nota("Guardar cualquier cambio pide el PIN del Dueño y queda registrado."), w=230, pad=8)


def C(titulo, i, content, modal_html=None, pie=True, sucio=False):
    g = (SUCIO if sucio else "") + btn("Guardar", "pri", "check", 34, "" if sucio else f"background: {BG}; color: {INK2}; border: 1px dashed {BORDE}") if pie else ""
    return G(titulo, "Configuración", "Configuración", f'{SP}{g}', subnav(i) + content, modal_html)


def col(*xs, flex="1", w=None):
    ws = f"flex: none; width: {w}px" if w else f"flex: {flex}; min-width: 0"
    return f'<div style="{ws}; min-height: 0; display: flex; flex-direction: column; gap: 12px">{"".join(xs)}</div>'


# ---------- Asistente
def burb(t, yo=False):
    st = f"align-self: flex-end; background: {NAVY}; color: #fff" if yo else f"align-self: flex-start; background: {INFO}; border: 1px solid #C9D6EA"
    return f'<div style="{st}; max-width: 78%; border-radius: 8px; padding: 9px 12px; font-size: 14px; line-height: 1.45">{t}</div>'


def uso(t):
    return f'<div style="align-self: flex-start; display: flex; align-items: center; gap: 6px; font-size: 12.5px; color: {INK2}">{icon("info", 14)}{t} <a href="#" style="color: {NAVY}; font-weight: 600">Ver los datos</a></div>'


def borrador(t, d, a):
    return f'<div style="align-self: flex-start; width: 78%; box-sizing: border-box; border: 1.5px solid {NAVY}; border-radius: 8px; background: #fff; padding: 10px 12px; display: flex; align-items: center; gap: 12px"><div style="flex: 1; min-width: 0"><div style="font-size: 11.5px; font-weight: 800; color: {NAVY}">BORRADOR · no se guardó nada todavía</div><div style="font-size: 14px; font-weight: 700">{t}</div><div style="font-size: 12.5px; color: {INK2}">{d}</div></div>{btn(a, "sec", None, 34)}</div>'


def entrada(v="", ph="Preguntá algo sobre tu negocio", off=False, adj=""):
    o = ""
    gris = f"background: {BG}; color: {INK2}; border: 1px dashed {BORDE}"
    if off:
        return (f'<div style="flex: none; display: flex; gap: 8px; align-items: center; border-top: 1px solid {LINE}; padding-top: 12px">{btn("Adjuntar una boleta", "sec", None, 40, gris)}{adj}'
                f'<span style="flex: 1; height: 40px; border: 1px dashed {BORDE}; border-radius: 6px; background: {BG}; display: flex; align-items: center; padding: 0 12px; font-size: 14px; color: {INK2}">Esperá a que termine de responder</span>{btn("Preguntar", "sec", None, 40, gris)}</div>')
    return (f'<div style="flex: none; {o}display: flex; gap: 8px; align-items: center; border-top: 1px solid {LINE}; padding-top: 12px">{btn("Adjuntar una boleta", "sec", None, 40)}{adj}'
            f'<span style="flex: 1; height: 40px; border: {"2px solid " + NAVY if v else "1px solid " + BORDE}; border-radius: 6px; background: #fff; display: flex; align-items: center; padding: 0 12px; font-size: 14px; color: {INK if v else INK2}">{v or ph}</span>{btn("Preguntar", "pri", None, 40)}</div>')


def lateral(cupo="12 de 30", agotado=False):
    h = tabla([("Antes preguntaste", None, "l")], [["¿Qué vendí más esta semana?"], ["¿Cuánto le debo a Distribuidora Sur?"], ["Armá un pedido para Paladini"], ["¿Qué productos dejan menos del 15 %?"], ["Cargá esta boleta"], ["¿Quién me debe hace más de 30 días?"], ["Etiquetas de lo que cambió de precio"]], None, 34, "Historial")
    ej = "".join(f'<a href="#" style="display: block; border: 1px solid {BORDE}; border-radius: 6px; padding: 7px 10px; font-size: 13px; color: {INK}; text-decoration: none">{t}</a>' for t in ("¿Cómo vengo este mes contra el anterior?", "¿Qué me conviene reponer mañana?", "Armá una oferta con lo que no se mueve"))
    return col(panel(f'<div style="display: flex; align-items: baseline; gap: 8px"><span style="font-size: 24px; font-weight: 900">{cupo}</span><span style="color: {INK2}; font-size: 13px">consultas de hoy</span></div><div style="height: 8px; background: {BG}; border: 1px solid {LINE}; border-radius: 4px; overflow: hidden"><div style="width: {100 if agotado else 40}%; height: 100%; background: {RED if agotado else NAVY}"></div></div>' + nota("El cupo vuelve a cero a la medianoche."), title="Cupo", flex="none"),
               panel(ej, title="Para probar", flex="none", gap=6), panel(h + nota("El asistente solo lee y arma borradores: nunca cambia precios, stock ni ventas por su cuenta."), title="Historial"), w=380)


def asistente(_):
    conv = (burb("¿Qué productos de Distribuidora Sur tengo que reponer y cuánto sale?", True) + uso("Usó 3 consultas: stock bajo, últimos costos y pedido mínimo.")
            + burb("Tenés <b>6 productos</b> de Distribuidora Sur por debajo del mínimo. Reponerlos sale <b>$214.800</b>, y el pedido mínimo del proveedor es $150.000, así que llegás.<br><br>Los que más apuran: <b>Fanta 1,5 L</b> (quedan 5) y <b>Schweppes tónica 1,5 L</b> (quedan 3).")
            + borrador("Pedido a Distribuidora Sur · 6 productos · $214.800", "Lo revisás y lo mandás vos desde Compras › Reposición.", "Abrir el pedido")
            + burb("¿Qué tengo que no se está moviendo?", True) + uso("Usó 1 consulta: productos sin ventas en 30 días.")
            + burb(f'Hay <b>3 productos</b> con stock y sin ventas hace más de 30 días: <b>Galletitas Sonrisas</b> (24), <b>Mermelada BC durazno</b> (11) y <b>Yerba Amanda 1 kg</b> (9).<div style="margin-top: 8px">{btn("Armar una oferta con estos", "sec", None, 32)}</div>')
            + borrador("Oferta · 3 productos", "Queda apagada en Ofertas: el precio y las fechas los ponés vos.", "Abrir la oferta"))
    chat = panel(f'<div style="flex: 1; min-height: 0; display: flex; flex-direction: column; gap: 10px; overflow: hidden">{conv}</div>' + entrada() + nota("«Armar una oferta con estos» aparece cuando la respuesta nombra de 1 a 5 productos que no se venden por peso. Deja un borrador y nunca prende la oferta. Si no se puede: «Con ese precio no queda margen.» · «Uno de esos productos ya está en otra oferta.»"), title="Conversación", right=btn("Empezar de nuevo", "sec", None, 30))
    return G("Asistente", "Asistente", "Asistente", "", chat + lateral())


def asistente_boleta(_):
    conv = (burb(f'<span style="display: flex; align-items: center; gap: 8px">{icon("printer", 16)} boleta-paladini-2212.jpg</span>Cargá esta boleta, es de Paladini.', True) + uso("Leyó la boleta. Te quedan 29 lecturas de boletas hoy.")
            + burb("Leí la boleta de <b>Frigorífico Paladini</b>: factura A 0004-00018822 del 22/12, <b>7 productos</b>, total <b>$212.900</b>.<br><br>Hay <b>2 renglones que no pude reconocer</b> y <b>1 costo que subió más del 10 %</b> (Jamón cocido). Revisalos antes de guardar.")
            + borrador("Compra a revisar · Frigorífico Paladini · $212.900", "Se abre en Compras › Leer boleta con lo leído y lo dudoso marcado.", "Revisar la compra")
            + burb("¿Cuánto vendí hoy de fiambrería?", True)
            + f'<div style="align-self: flex-start; display: flex; align-items: center; gap: 10px; font-size: 13.5px; color: {INK2}"><span style="width: 14px; height: 14px; border: 2px solid {NAVY}; border-right-color: transparent; border-radius: 50%"></span>Buscando en tus ventas… paso 2 de 6 {btn("Cancelar", "sec", None, 28)}</div>')
    adj = f'<span style="display: flex; align-items: center; gap: 6px; height: 40px; padding: 0 10px; border: 1px solid {BORDE}; border-radius: 6px; font-size: 12.5px; white-space: nowrap">Proveedor: <b>Paladini</b> {icon("down", 14)}</span>'
    chat = panel(f'<div style="flex: 1; min-height: 0; display: flex; flex-direction: column; gap: 10px; overflow: hidden">{conv}</div>' + entrada(off=True, adj=adj) + nota("Al adjuntar una boleta hay que decir de qué proveedor es. Mientras responde no se puede preguntar otra cosa; si tarda más de 90 segundos: «Tardó demasiado. Probá de nuevo con una pregunta más corta.»"), title="Conversación", right=btn("Empezar de nuevo", "sec", None, 30))
    return G("Boleta adjunta y respondiendo", "Asistente", "Asistente", "", chat + lateral("13 de 30"))


def asistente_estados(_):
    def caja_(t, cuerpo):
        return panel(cuerpo, title=t)
    a = caja_("Apagado", vacio("off", "El asistente está apagado.", "Se prende en Configuración › Asistente e IA.", btn("Ir a Configuración", "sec", None, 34)))
    b = caja_("Sin clave", vacio("alert", "Falta cargar la clave de la IA.", "Sin la clave el asistente no puede responder.", btn("Cargar la clave", "pri", None, 34)))
    c = caja_("Cupo agotado", vacio("alert", "Ya usaste las 30 consultas de hoy.", "Mañana vuelve a estar disponible. El resto del sistema anda igual."))
    d = caja_("Sin internet", vacio("wifi", "Sin internet.", "El asistente necesita conexión. La caja sigue funcionando.", btn("Probar de nuevo", "sec", None, 34)))
    e = caja_("No es el Dueño", vacio("lock", "El asistente es solo para el Dueño.", "Entrá con tu usuario y tu PIN para usarlo.", btn("Cambiar de usuario", "sec", None, 34)))
    f_ = caja_("No pudo responder", burb("¿Cuánto gané el año pasado?", True) + aviso("err", "No pude responder eso.", "Solo tengo datos desde que empezaste a usar el sistema (03/2025).", "Probar de nuevo") + SP)
    return G("Estados", "Asistente", "Asistente", "", f'<div style="flex: 1; min-height: 0; display: grid; grid-template-columns: 1fr 1fr 1fr; grid-template-rows: 1fr 1fr; gap: 12px">{a}{b}{c}{d}{e}{f_}</div>')


# ---------- Configuración
def local(_):
    datos = panel(fila(field("Nombre del local", "El Molino", fid="ln")) + fila(field("Dirección", "Av. San Martín 1420, Villa Ballester", fid="ld")) + fila(field("Teléfono", "11 5555-0100", fid="lt"), field(f"Mensaje al pie del ticket {NUEVO}", "¡Gracias por su compra!", flex="1.6", fid="lm")), title="Tu local", flex="none")
    tk = panel(f'<div><div style="font-size: 12px; font-weight: 600; color: {INK2}">Ticket al cobrar</div><div style="display: flex; gap: 22px">{radio("Imprimir siempre", True)}{radio("Preguntar cada vez")}{radio("No imprimir", False, "se saca después desde Ventas")}</div></div>'
               + fila(sel("Ancho de la letra", "Normal · 48 letras por renglón"), sel("Conexión del cajón", "Conector 2 (el más común)")) + fila(btn("Imprimir una prueba", "sec", "printer"), btn("Abrir el cajón", "sec", "drawer"), al="center")
               + nota("«Abrir el cajón» pide el PIN. Errores: «La impresora no respondió.» · «Salió una parte: no sabemos si se imprimió.» · «La impresora está ocupada.» El ancho y el cajón se aplican al reiniciar."), title="Impresora y cajón", flex="none")
    bal = panel(fila(sel("Formato del archivo", "Genérico 1"), field("Carpeta donde se guarda", "/home/pos/balanza", flex="1.6", fid="bc")) + fila(sel("Etiquetas de la balanza", "Empiezan con 20 · llevan el peso"), SP) + aviso("ok", "plu.csv · 48 productos · actualizado hoy 08:02.", "Se carga en la balanza con el programa del fabricante.", "Actualizar el archivo"), title="Balanza", flex="none")
    prev = panel(f'<div style="align-self: center; width: 250px; border: 1px solid {LINE}; background: #fff; padding: 14px 12px; font-family: ui-monospace, monospace; font-size: 11.5px; line-height: 1.5; text-align: center"><b style="font-size: 15px">EL MOLINO</b><br>Av. San Martín 1420<br>Villa Ballester<br>Tel. 11 5555-0100<br>--------------------------------<div style="text-align: left">22/12/2026 19:52&nbsp;&nbsp;&nbsp;Venta 1.284<br>Atendió: Ana<br><br>2 x Coca-Cola 2,25 L&nbsp;&nbsp;&nbsp;&nbsp;7.900,00<br>0,350 kg Jamón cocido&nbsp;&nbsp;5.215,00<br>1 x Pan francés&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;2.800,00</div>--------------------------------<br><b style="font-size: 14px">TOTAL&nbsp;&nbsp;$15.915,00</b><br><br>¡Gracias por su compra!</div>' + SP + nota("Así sale el encabezado con lo que cargaste. Un dato vacío no imprime su línea."), title="Así sale el ticket", w=330)
    return C("Local y equipos", 0, col(datos, tk, bal) + prev)


def teclas(_):
    filas = [("Cobrar", "Espacio", ""), ("Buscar por nombre", "M", ""), ("Buscar por referencia", "B", ""), ("Elegir cliente", "W", ""), ("Pedir factura", "C", ""), ("Retiro de caja", "R", ""), ("Pago a proveedor", "Y", ""), ("Mandar a espera", "F3", ""), ("Ver en espera", "Q", ""), ("Recargo", "E", ""), ("Descuento", "D", "Cambiada"), ("Abrir el cajón", "G", ""), ("Cierre de turno", "Z", ""), ("Ayuda de teclas", "H", "")]
    t = tabla([("Acción", None, "l"), ("Tecla", 110, "l"), ("", 100, "l"), ("", 120, "r")], [[a, f'<kbd style="border: 1px solid {BORDE}; border-radius: 4px; padding: 1px 8px; font: 700 12.5px Inter">{k}</kbd>', estado(m, "info") if m else "", btn("Cambiar", "sec", None, 28)] for a, k, m in filas], 10, 36, "Teclas")
    cap = aviso("info", "Apretá la tecla nueva para «Descuento»…", "Esc cancela. Si ya la usa otra acción: «Esa tecla ya abre el cajón. Elegí otra.»")
    ed = panel(fila(buscar("Buscar una acción"), btn("Volver a las teclas de fábrica", "sec", None, 34), al="center") + cap + t + nota("En la caja las letras son comandos solo mientras no estás escribiendo en un campo."), title="Teclas de la caja")
    mas = panel(sw("Mostrar los más usados en la caja", True, "Botones con los productos que más se venden sin código.") + fila(sel("Cuántos", "16 productos"), sel("Mirando las ventas de", "Los últimos 7 días")) + nota("Se eligen solos al abrir el turno, entre lo que se vende sin código. Se aplica al reiniciar el programa."), title="Más usados", flex="none")
    bus = panel(sw("Juntar escaneos repetidos", True, "Dos veces el mismo código suma cantidad en un solo renglón.") + sw("Búsqueda tolerante", True, "Encuentra aunque haya un error de tipeo y usa los sinónimos.") + fila(field("Ordenar por lo más vendido en", "30", suffix="días", fid="bd"), SP) + nota("El lector se prueba y se ajusta en Diagnóstico."), title="Búsqueda y lector", flex="none")
    return C("Caja y teclas", 1, ed + col(mas, bus, w=420))


def fiado_precios(_):
    fi = panel(sw("Permitir vender fiado", True, "Apagado, «Fiado» no aparece en el cobro y Clientes queda solo para consultar.") + fila(field("Plazo general para pagar", "30", suffix="días", fid="fp"), field("Límite de deuda para clientes nuevos", "$50.000", fid="fl"))
               + nota("Vacío, los clientes nuevos arrancan sin límite. Cambiarlo pide el PIN del Dueño y no toca a los clientes que ya están. El límite y el plazo se pueden cambiar cliente por cliente. Fiar por encima del límite siempre pide el PIN."), title="Fiado", flex="none")
    pr = panel(fila(sel("Redondear los precios calculados", "Hacia arriba, a $50"), field("Avisar precio sin cambiar a los", "30", suffix="días", fid="pd"))
               + nota("El redondeo vale para costo + margen y para los aumentos por porcentaje. Los cobros nunca se redondean. El margen se define por categoría, en Productos › Categorías. Una oferta que deja menos del 15 % avisa y pide el PIN."), title="Precios", flex="none")
    st = panel(sw("Controlar el stock", True, "Apagado, no se descuenta ni se avisa de faltantes.") + nota("El stock nunca frena una venta: se puede vender aunque figure en cero."), title="Stock", flex="none")
    fu = panel(nota("Al dar de alta un código desconocido se busca el nombre y la foto. Solo se envía el código.") + sw("Open Food Facts", True, "Alimentos, limpieza, perfumería y mascotas.") + sw("Precios Claros", True, "Productos de supermercados argentinos.") + aviso("apag", "Con las dos apagadas", "el producto nuevo se carga todo a mano."), title="Dónde se buscan los códigos nuevos", flex="none")
    im = panel(tabla([("Impuesto de las compras", None, "l"), ("Alícuota", 90, "r"), ("", 70, "r")], [["IVA 21 %", "21 %", btn("Quitar", "sec", None, 26)], ["IVA 10,5 %", "10,5 %", btn("Quitar", "sec", None, 26)], ["Percepción de IIBB", "3 %", btn("Quitar", "sec", None, 26)], ["Impuestos internos", "a mano", btn("Quitar", "sec", None, 26)]], None, 34, "Impuestos") + fila(btn("Agregar un impuesto", "sec", "plus", 32)) + nota("Son los renglones que aparecen al cargar una compra, para llegar al costo real."), title="Impuestos de las compras")
    return C("Fiado, precios y stock", 2, col(fi, pr, st) + col(fu, im))


CUENTAS = [("Efectivo", "Caja del local", "Siempre disponible", "ok"), ("MP Local", "CUIT 27-18456789-3", "Conectada", "ok"), ("MP Verdulería", "CUIT 20-30111222-7", "Revisar", "err"), ("Posnet Banco Nación", "El Molino · tarjeta a mano", "A mano", "info"), ("Fiado", "Cuenta corriente", "Prendido", "ok")]


def cuentas_lista(s=1):
    out = ""
    for i, (n, d, e, k) in enumerate(CUENTAS):
        st = f"background: {SEL}; box-shadow: inset 4px 0 0 {NAVY}" if i == s else ""
        out += f'<div style="display: flex; align-items: center; gap: 8px; padding: 7px 10px; {ROW}; {st}"><div style="flex: 1; min-width: 0"><div style="font-weight: 700; {NW}">{n}</div><div style="font-size: 12px; color: {INK2}; {NW}">{d}</div></div>{estado(e, k)}</div>'
    return panel(f'<div style="margin: -12px">{out}</div>{SP}' + fila(btn("Cuenta nueva", "sec", "plus", 34)), title="Con qué se cobra", w=330)


def cuenta_ficha(mal=False):
    datos = panel(fila(field("Nombre", "MP Verdulería" if mal else "MP Local", fid="cn"), sel("Negocio que factura", "Verdulería · 20-30111222-7" if mal else "El Molino · 27-18456789-3", flex="1.4")) + f'<div><div style="font-size: 12px; font-weight: 600; color: {INK2}">Con qué se cobra en esta cuenta</div><div style="display: flex; gap: 18px">{check("Transferencia", True)}{check("QR", True)}{check("Tarjeta con Point", not mal)}{check("Tarjeta a mano")}</div></div>', title="Datos", flex="none")
    if mal:
        mp = panel(aviso("err", "Mercado Pago rechazó la conexión.", "La clave venció o se cambió. Mientras tanto, esta cuenta cobra a mano.", "Volver a conectar") + kv([("Última vez que anduvo", "21/12 18:40"), ("Caja del QR", "Sin elegir"), ("Terminal Point", "—")]) + aviso("at", "Falta elegir la caja del QR.", "Sin caja no se puede cobrar con QR.", "Elegir"), title="Mercado Pago", flex="none")
    else:
        mp = panel(aviso("ok", "Conectada con Mercado Pago.", "Probada hoy 08:02 · la cuenta es de 27-18456789-3.") + fila(sel("Caja del QR", "Caja 1 · mostrador"), sel("Terminal Point", "Point Smart · 4471")) + fila(btn("Probar la conexión", "sec"), btn("Cambiar la clave", "sec", "lock"), btn("Desconectar", "danger"), al="center") + nota("La clave de Mercado Pago se guarda cifrada y nunca se muestra."), title="Mercado Pago", flex="none")
    rec = panel(sw("Ver los cobros que entran sin venta", True, "Aparecen en Cobros y en el panel de la caja.") + sw("Facturarlos solos", not mal, "Cada cobro sin venta sale como Factura C a Consumidor Final.") + sw("Sonar cuando entra un cobro", True, "Apagado, solo se resalta en el panel de la caja.") + fila(field("Comisión de tarjeta a mano", "1,8", suffix="%", fid="cc"), field("Comisión de QR y transferencia", "la que informa Mercado Pago", flex="1.6", fid="cq")), title="Cobros recibidos y comisiones", flex="none")
    pie = fila(btn("Dar de baja la cuenta", "danger"), nota("Una cuenta con cobros no se borra: deja de usarse y su historial queda."), al="center")
    return col(datos, mp, rec, pie)


def cuentas(_): return C("Cuentas de cobro", 3, cuentas_lista(1) + cuenta_ficha(), sucio=True)
def cuenta_mal(_): return C("Cuenta para revisar", 3, cuentas_lista(2) + cuenta_ficha(True))


def cuenta_conectar(_):
    m = modal("Conectar con Mercado Pago", f'<span style="font-size: 14px">Pegá la clave de la cuenta <b>MP Verdulería</b>.</span>' + fila(field("Clave de Mercado Pago (Access Token)", "••••••••••••••••••••••••••••3f9a", fid="tk")) + nota("La encontrás en Mercado Pago › Tu negocio › Configuración › Credenciales. Se guarda cifrada.")
              + aviso("err", "Esa clave es de otro CUIT (27-18456789-3).", "Esta cuenta factura con 20-30111222-7. Usá la clave de esa cuenta de Mercado Pago.") + pin_row(), SP + btn("Volver", "sec") + btn("Conectar", "pri", "check"), 540)
    m2 = modal("Elegir la caja del QR", nota("Es el QR impreso que tenés en el mostrador.") + radio("Caja 1 · mostrador", True, "Sucursal Verdulería") + radio("Caja 2 · fondo", False, "Sucursal Verdulería") + aviso("info", "¿No aparece?", "Creala en Mercado Pago › Tu negocio › Cajas y volvé a tocar «Actualizar».", "Actualizar"), SP + btn("Volver", "sec") + btn("Usar esta caja", "pri", "check"), 440)
    return C("Conectar y elegir la caja", 3, cuentas_lista(2) + cuenta_ficha(True), m + m2)


def fiscal(_):
    lista = ""
    for i, (n, c, e, k) in enumerate([("El Molino", "27-18456789-3", "92 % del tope", "at"), ("Verdulería", "20-30111222-7", "El certificado vence en 12 días", "at")]):
        st = f"background: {SEL}; box-shadow: inset 4px 0 0 {NAVY}" if i == 0 else ""
        lista += f'<div style="padding: 8px 10px; {ROW}; {st}"><div style="font-weight: 700">{n}</div><div style="font-size: 12px; color: {INK2}">CUIT {c}</div>{estado(e, k)}</div>'
    topes = tabla([("Cat.", None, "l"), ("Tope anual", 120, "r"), ("Vale desde", 90, "r")], [["A", "$10.277.988", "08/2026"], ["B", "$15.058.447", "08/2026"], ["C", "$21.113.696", "08/2026"], ["<b>D</b>", "<b>$26.212.853</b>", "08/2026"], ["E", "$30.833.964", "08/2026"], ["F", "$38.642.048", "08/2026"]], 3, 30, "Topes")
    izq = col(panel(f'<div style="margin: -12px">{lista}</div>' + SP + fila(btn("Agregar un CUIT", "sec", "plus", 32)), title="Negocios · 2", flex="none"), panel(topes + fila(btn("Cambiar los topes", "sec", None, 30)) + aviso("at", "En enero toca revisar la categoría.", "La recategorización vence el 5 de febrero. Llevale al contador lo facturado en 12 meses: $24.115.800."), title="Topes del monotributo"), w=330)
    arca = panel(aviso("ok", "Conectado con ARCA, en Producción.", "Probado hoy 08:02 · punto de venta 3 · el certificado vence el 14/08/2027.") + fila(btn("Probar la conexión", "sec"), btn("Cambiar el certificado", "sec", "lock"), al="center"), title="Conexión con ARCA", flex="none")
    tope = panel(f'<div style="display: flex; align-items: baseline; gap: 8px"><span style="font-size: 24px; font-weight: 900">$24.115.800</span><span style="color: {INK2}; font-size: 13px">facturado en los últimos 12 meses, de $26.212.853</span></div><div style="height: 12px; background: {BG}; border: 1px solid {LINE}; border-radius: 6px; overflow: hidden"><div style="width: 92%; height: 100%; background: {AMB}"></div></div>'
                 + f'<div style="font-size: 13px">{estado("Estimación: a este ritmo pasás el tope en 1 mes.", "at")} <span style="color: {INK2}">Si alternás de cuenta, cambia.</span></div>' + fila(sel("Categoría", "D"), field("Punto de venta", "3", fid="tpv"), SP) + nota("Avisa al llegar al 80 % y al 95 % del tope. En una venta de $10.000.000 o más se pide el DNI. Mide lo facturado, no los ingresos brutos que usa ARCA para recategorizar."), title="Tope y proyección", flex="none")
    dat = panel(fila(field("Razón social", "Carlos Alberto Benítez", flex="1.4", fid="fr"), field("Domicilio fiscal", "Av. San Martín 1420, Villa Ballester", flex="1.6", fid="fdm")) + fila(field("Ingresos Brutos", "27-18456789-3", fid="fi"), field("Inicio de actividades", "01/03/2019", fid="fa"), sel("Condición", "Responsable Monotributo")), title="Datos que salen en la factura", flex="none")
    rub = panel(f'<div style="display: flex; gap: 18px">{check("Almacén", True)}{check("Fiambrería", True)}{check("Panadería", True)}{check("Verdulería")}</div>' + nota("Un ticket con un rubro sin marcar avisa al cobrar con esta cuenta. Sin ninguno marcado, factura todos."), title="Rubros que factura", flex="none")
    return C("Facturación y tope", 4, izq + col(arca, tope, dat, rub))


def certificado(_):
    def est(t, av, cuerpo):
        return panel(av + cuerpo, title=t)
    a = est("Sin certificado", aviso("err", "Falta cargar el certificado de ARCA.", "Sin certificado este negocio no puede facturar."), nota("Hacen falta dos archivos: el certificado que te da ARCA y su clave. Los prepara quien te instala el sistema.") + fila(btn("Cargar el certificado y la clave", "pri"), al="center") + SP)
    b = est("Vence pronto", aviso("at", "El certificado vence en 12 días (03/01/2027).", "Renovalo antes para no dejar de facturar."), kv([("Certificado", "Cargado el 03/01/2025"), ("Punto de venta", "2")]) + fila(btn("Renovar el certificado", "pri"), al="center") + SP)
    c = est("Vencido", aviso("err", "El certificado venció el 03/01/2027.", "Las facturas de este negocio quedan pendientes hasta que cargues uno nuevo."), fila(btn("Cargar el certificado nuevo", "pri"), al="center") + SP)
    d = est("Modo prueba", aviso("info", "Conectado con ARCA en Modo prueba.", "Las facturas no son reales. Sirve para probar antes de empezar."), nota("Pasar a Producción se hace una sola vez, al instalar. Si ves esto en el local, avisá a quien te instaló el sistema.") + SP)
    e = est("Falta el punto de venta", aviso("at", "Falta el punto de venta.", "Sin él, los pagos digitales de este negocio no se facturan."), fila(field("Punto de venta", "", w=160, fid="pv"), btn("Guardar", "pri"), al="flex-end") + nota("Es el que diste de alta en ARCA como «Factura electrónica – Web services».") + SP)
    f_ = est("Probando", f'<div style="display: flex; align-items: center; gap: 10px; font-size: 14px"><span style="width: 16px; height: 16px; border: 2px solid {NAVY}; border-right-color: transparent; border-radius: 50%"></span>Consultando a ARCA…</div>', aviso("err", "ARCA no respondió.", "Puede ser internet o que ARCA esté caído. No cambia nada de lo cargado.", "Probar de nuevo") + SP)
    return C("Estados del certificado y la conexión", 4, f'<div style="flex: 1; min-height: 0; display: grid; grid-template-columns: 1fr 1fr 1fr; grid-template-rows: 1fr 1fr; gap: 12px">{a}{b}{c}{d}{e}{f_}</div>', pie=False)


def usuarios_c():
    t = tabla([("Usuario", 70, "l"), ("Es", 60, "l"), ("Estado", None, "l"), ("Entró", 88, "l"), ("", 252, "r")], [["Carlos", "Dueño", estado("Activo", "ok"), "Hoy 17:40", btn("Cambiar el PIN", "sec", None, 28)], ["<b>Ana</b>", "Cajero", estado("Activo", "ok"), "Hoy 08:02", f'<span style="display: inline-flex; gap: 6px">{btn("Cambiar el PIN", "sec", None, 28)}{btn("Dar de baja", "danger", None, 28)}</span>'],
               ["<b>Lucía</b>", "Cajero", estado("Bloqueada", "err"), "21/12 19:55", f'<span style="display: inline-flex; gap: 6px">{btn("Desbloquear", "sec", "lock", 28)}{btn("Cambiar el PIN", "sec", None, 28)}</span>'], ["Marcos", "Cajero", estado("De baja", "off"), "02/09", btn("Reactivar", "sec", None, 28)]], 1, 44, "Usuarios")
    puede = tabla([("", None, "l"), ("Cajero", 84, "l"), ("Dueño", 56, "l")], [[a, estado("Sí", "ok") if c == 1 else (estado("Con PIN", "info") if c == 2 else estado("No", "off")), estado("Sí", "ok")] for a, c in (("Vender y cobrar", 1), ("Abrir y cerrar el turno", 1), ("Cargar productos", 1), ("Ver clientes y cobros", 1), ("Fiar sobre el límite", 2), ("Compras y ofertas", 0), ("Ver costos y ganancia", 0), ("Configuración", 0))], None, 32, "Lo que no cambia")
    perm = (sw("Hacer descuentos", True, "Sin pedirte el PIN.") + sw("Abrir el cajón sin venta", True, "Queda anotado cada vez.") + sw("Hacer devoluciones", False, "Apagado: cada devolución pide tu PIN.")
            + aviso("info", "Aun con permiso, la devolución pide tu PIN", "si anula la venta entera o si lo devuelto pasa la mitad del total. Devolver una seña o un envase lo pide siempre.") + fila(SP, btn("Guardar los permisos de Ana", "pri", "check", 34), al="center") + nota("Guardar pide el PIN del Dueño y queda registrado."))
    return col(panel(aviso("err", "Lucía está bloqueada hasta las 20:12.", "Puso mal el PIN 5 veces. Se desbloquea sola a los 5 minutos, o ya mismo con «Desbloquear» y tu PIN.") + t + fila(btn("Usuario nuevo", "sec", "plus", 34)) + nota("El PIN tiene de 4 a 8 números. Nadie puede ver el PIN de otro: solo cambiarlo. Los usuarios no se borran, se dan de baja."), title="Quiénes usan el sistema")) + col(panel(perm, title="Permisos de Ana", flex="none"), panel(puede + nota("«Con PIN»: lo hace el cajero si ponés tu PIN en el momento."), title="Igual para todos los cajeros"), w=400)


def usuarios(_): return C("Usuarios y PIN", 5, usuarios_c(), pie=False)


def pinbox(lab, n, malo=False):
    c = f'<span style="width: 170px; height: 40px; border: 2px solid {RED if malo else NAVY}; border-radius: 6px; display: flex; align-items: center; padding: 0 12px; font-size: 19px; letter-spacing: .2em; box-sizing: border-box">{"•" * n}<span style="width: 1.5px; height: 20px; background: {NAVY}"></span></span>'
    return f'<div><div style="font-size: 12px; font-weight: 600; color: {INK2}; margin-bottom: 3px">{lab}</div><div style="display: flex; gap: 6px">{c}</div></div>'


def usuario_nuevo(_):
    m = modal("Usuario nuevo", fila(field("Nombre", "Sofía", fid="un"), sel("Qué puede", "Cajero")) + f'<div style="display: flex; gap: 24px">{pinbox("PIN", 4)}{pinbox("Repetí el PIN", 4, True)}</div>' + err("Los dos PIN no coinciden.") + pin_row("Crear un usuario pide el PIN del Dueño."), SP + btn("Volver", "sec") + btn("Crear el usuario", "pri", "check"), 460)
    m2 = modal("Cambiar el PIN de Ana", f'<div style="display: flex; gap: 24px">{pinbox("PIN nuevo", 2)}{pinbox("Repetí el PIN", 0)}</div>' + nota("Ana lo va a usar desde la próxima vez que entre. «Ese PIN ya lo usa otra persona. Elegí otro.»") + pin_row("Cambiar el PIN de otro pide el PIN del Dueño."), SP + btn("Volver", "sec") + btn("Cambiar el PIN", "pri", "check"), 420)
    return C("Usuario nuevo y cambio de PIN", 5, usuarios_c(), m + m2, pie=False)


COPIAS = [("Hoy 20:01", "Cierre del turno de Ana", "48 MB", "Subiendo… 60 %", "t", ""), ("Hoy 13:10", "A mano · Carlos", "48 MB", "Subida a Google Drive", "ok", ""), ("21/12 20:31", "Cierre del turno de Lucía", "48 MB", "Subida a Google Drive", "ok", ""), ("20/12 20:12", "Cierre del turno de Ana", "47 MB", "Subida a Google Drive", "ok", ""), ("19/12 20:40", "Cierre del turno de Ana", "47 MB", "No se subió: sin internet", "err", "Reintentar"),
          ("18/12 20:05", "Cierre del turno de Lucía", "47 MB", "Subida a Google Drive", "ok", ""), ("17/12 20:22", "Antes de actualizar el sistema", "46 MB", "Subida a Google Drive", "ok", ""), ("17/12 20:02", "Cierre del turno de Ana", "46 MB", "Subida a Google Drive", "ok", ""), ("16/12 20:10", "Cierre del turno de Ana", "46 MB", "No se guardó: disco lleno", "err", "Ver el disco"), ("15/12 20:18", "Cierre del turno de Lucía", "46 MB", "Subida a Google Drive", "ok", "")]


def copias_c(conectado=True, rec=False):
    def acc(e, a):
        if a: return btn(a, "sec", None, 28)
        return btn("Recuperar", "sec", None, 28) if "Subiendo" not in e else ""
    t = tabla([("Cuándo", 110, "l"), ("Por qué se hizo", None, "l"), ("Tamaño", 70, "r"), ("Estado", 200, "l"), ("", 124, "r")], [[f, p, s_, estado(e, k), acc(e, a)] for f, p, s_, e, k, a in COPIAS], 2 if rec else None, 38, "Copias")
    if conectado:
        dr = panel(aviso("ok", "Conectado a Google Drive.", "Las copias van a la carpeta «POS Backups».") + kv([("Última copia subida", "21/12 20:31"), ("Espacio usado", "1,4 GB")]) + fila(btn("Desconectar", "danger"), al="center"), title="Google Drive", flex="none")
    else:
        dr = panel(aviso("err", "Sin conectar a Google Drive.", "Las copias quedan solo en esta PC: si se rompe, se pierde todo.") + fila(btn("Conectar con Google Drive", "pri"), al="center"), title="Google Drive", flex="none")
    cl = panel(aviso("ok", "La contraseña de las copias está cargada.", "Se cargó el 03/03/2025.") + fila(btn("Cambiar la contraseña", "sec", "lock"), al="center") + aviso("at", "Guardala en un lugar seguro, fuera de esta PC.", "Sin ella no se puede recuperar ninguna copia. No hay forma de recuperarla."), title="Contraseña de las copias", flex="none")
    rs = panel(aviso("at", "Hace 34 días que no se prueba recuperar una copia.", "Conviene probarlo una vez por mes, en otra PC.", "Ya lo probé") + nota("Tocá «Recuperar» en la copia a la que querés volver. Pide tu PIN y la contraseña de las copias, y te muestra qué se pierde antes de hacer nada. «Ya lo probé» pide el PIN y apaga el aviso por 30 días.") + SP, title="Recuperar una copia")
    return col(panel(aviso("at", "La copia del 19/12 no se subió.", "Quedó guardada en la PC. Se puede reintentar ahora.") + t + nota("Se hace una copia sola en cada cierre de turno; «Hacer una copia ahora» pide el PIN del Dueño. Se muestran las últimas 10. Las fotos de productos y de boletas no entran en la copia.")
               + nota("Otros estados de «Hacer una copia ahora»: «Ya hay una copia en curso. Esperá a que termine.» · «Falta la contraseña de las copias. Cargala primero.» · «No se pudo hacer la copia. Revisá el disco.»"), title="Últimas copias", right=btn("Hacer una copia ahora", "sec", None, 32))) + col(dr, cl, rs, w=370)


def copias(_): return C("Copias de seguridad", 6, copias_c(), pie=False)


def recuperar(_):
    a = modal("Recuperar la copia del 21/12 20:31", f'<span style="font-size: 14px">Paso 1 de 2 · Para abrir la copia hacen falta las dos cosas.</span>' + pin_row("PIN del Dueño.") + fila(field("Contraseña de las copias", "••••••••••••••", fid="rc"))
              + nota("Errores: «Esa no es la contraseña de las copias.» · «La copia está dañada: probá con otra.» · «Esa copia es de otra versión del sistema.» · «Ahora no se puede: cerrá el turno y terminá los cobros en curso.»"),
              SP + btn("Volver", "sec") + btn("Abrir la copia", "pri"), 390)
    b = modal("Vas a volver al 21/12 20:31", f'<span style="font-size: 14px">Paso 2 de 2 · Todo lo que se hizo después de esa copia <b>se pierde</b>:</span>' + kv([("Ventas", "75"), ("Facturas", "31"), ("Movimientos de cuentas de clientes", "12")])
              + aviso("err", "Las 31 facturas siguen existiendo en ARCA.", "Acá no van a figurar: avisale a tu contador.") + aviso("at", "Las fotos de productos y de boletas no cambian.", "")
              + fila(field("Para confirmar, escribí VOLVER", "VOLVER", fid="rv")) + nota("El sistema se reinicia solo y tarda cerca de un minuto. La pantalla espera y avisa cómo salió. Si pasan 10 minutos sin confirmar, hay que empezar de nuevo."),
              SP + btn("No recuperar", "sec") + btn("Volver al 21/12 20:31", "danger"), 430)
    c = modal("Copia recuperada", aviso("ok", "El sistema volvió al 21/12 20:31.", "Ya podés abrir el turno.") + aviso("at", "Hay que emparejar esta pantalla de nuevo.", "Te va a pedir el PIN del Dueño.")
              + nota("Si falla: «No se pudo recuperar la copia. El sistema quedó como estaba.», con el motivo debajo."), SP + btn("Seguir", "sec"), 330)
    return C("Recuperar una copia", 6, copias_c(rec=True), a + b + c, pie=False)


def copias_conectar(_):
    m = modal("Conectar con Google Drive", f'<span style="font-size: 14px">Desde el celular o cualquier computadora:</span><ol style="margin: 0; padding-left: 20px; font-size: 14px; line-height: 1.7"><li>Entrá a <b>google.com/device</b></li><li>Escribí este código:</li></ol><div style="align-self: center; border: 2px solid {NAVY}; border-radius: 8px; padding: 10px 28px; font-size: 32px; font-weight: 900; letter-spacing: .12em">HQTR-MBKL</div><ol start="3" style="margin: 0; padding-left: 20px; font-size: 14px; line-height: 1.7"><li>Elegí tu cuenta de Google y tocá «Permitir».</li></ol>'
              + f'<div style="display: flex; align-items: center; gap: 10px; font-size: 13.5px; color: {INK2}"><span style="width: 14px; height: 14px; border: 2px solid {NAVY}; border-right-color: transparent; border-radius: 50%"></span>Esperando que autorices… el código vence en 14:20</div>' + nota("El sistema solo puede ver los archivos que él mismo sube, no el resto de tu Drive."), SP + btn("Cancelar", "sec"), 460)
    m2 = modal("El código venció", aviso("err", "Pasaron 15 minutos y no se autorizó.", "Pedí un código nuevo y probá de nuevo.") + nota("Otros avisos: «Google rechazó el permiso. Probá de nuevo y tocá Permitir.» · «Sin internet. Conectá la PC y probá de nuevo.»"), SP + btn("Cerrar", "sec") + btn("Pedir un código nuevo", "pri"), 400)
    m3 = modal("Contraseña de las copias", fila(field("Contraseña nueva", "••••••••••••••", fid="c1")) + fila(field("Repetila", "••••••••••", fid="c2")) + err("Las dos contraseñas no coinciden.") + nota("Anotala en papel y guardala fuera de esta PC: no se puede recuperar.") + pin_row(), SP + btn("Volver", "sec") + btn("Guardar", "pri", "check"), 400)
    return C("Conectar Drive y contraseña", 6, copias_c(False), m + m2 + m3, pie=False)


def ia(_):
    a = panel(sw("Funciones con inteligencia artificial", True, "Lectura de boletas y listas, quitar el fondo de las fotos y el asistente.") + sw("Asistente de consultas", True, "Solo para el Dueño. Lee tus datos y arma borradores; nunca cambia nada solo.") + aviso("info", "Qué sale de tu PC:", "tu pregunta y los datos que hacen falta para responderla (ventas, costos, márgenes), solo cuando preguntás. Las fotos de boletas, solo cuando tocás «Leer boleta»."), title="Prender y apagar", flex="none")
    cl = panel(aviso("ok", "La clave de la IA está cargada.", "Termina en …x7Qk · se cargó el 10/12.") + fila(btn("Cambiar la clave", "sec", "lock"), btn("Borrar la clave", "danger"), al="center") + nota("La clave es de Google (Gemini). Se guarda cifrada y nunca se muestra entera."), title="Clave", flex="none")
    cu = panel(tabla([("Uso de hoy", None, "l"), ("Usado", 90, "r"), ("Tope", 80, "r")], [["Consultas al asistente", "12", "30"], ["Boletas leídas", "1", "30"], ["Listas de precios leídas", "0", "30"], ["Fotos sin fondo", "3", "30"]], None, 36, "Uso") + nota("Los topes cuidan el gasto. Vuelven a cero a la medianoche."), title="Uso y topes", right=NUEVO)
    est = panel(aviso("err", "No se puede leer la clave guardada.", "Pasa si se restauró una copia en otra PC. Cargala de nuevo.", "Cargar la clave") + aviso("at", "Falta cargar la clave.", "Sin clave, las funciones con IA no andan.", "Cargar la clave") + aviso("err", "Google rechazó la clave.", "Revisá que esté bien copiada y que la cuenta tenga saldo.") + aviso("apag", "Apagado.", "El asistente y la lectura con IA no aparecen en el sistema.") + SP, title="Otros estados", w=440)
    return C("Asistente e IA", 7, col(a, cl, cu) + est)


def diagnostico(_):
    lec = panel(f'<span style="height: 40px; border: 2px solid {NAVY}; border-radius: 6px; display: flex; align-items: center; padding: 0 12px; font-size: 15px; font-weight: 600">7790895000997</span>' + kv([("Tiempo entre teclas del lector", "11 ms"), ("Lo más lento que escribió", "18 ms")]) + fila(field("Más rápido que esto, es el lector", "50", suffix="ms", fid="lu"), btn("Guardar", "sec", None, 34), al="flex-end") + aviso("ok", "El lector anda bien.", "Escribe mucho más rápido que una persona.") + nota("Escaneá cualquier producto con el cursor en el recuadro."), title="Lector de códigos")
    tec = panel(f'<div style="display: flex; flex-wrap: wrap; gap: 5px">' + "".join(f'<kbd style="min-width: 30px; height: 30px; box-sizing: border-box; padding: 0 8px; border: 1px solid {BORDE}; border-radius: 4px; display: flex; align-items: center; justify-content: center; font: 700 12.5px Inter; {"background: " + SEL + "; border-color: " + NAVY if k in ("F2", "Espacio", "Z", "Alt") else ""}">{k}</kbd>' for k in ("Esc", "F1", "F2", "F3", "F4", "F5", "F6", "Q", "W", "E", "R", "T", "Y", "A", "S", "D", "F", "G", "H", "Z", "X", "C", "B", "Alt", "Espacio", "Enter", "+", "−")) + '</div>' + kv([("Última tecla", "Alt + Z"), ("Qué hace en la caja", "Informe de ventas")]) + nota("Apretá cualquier tecla para ver si llega. Las marcadas ya se probaron."), title="Prueba de teclas")
    mem = panel(kv([("Ticket de prueba", "50 productos"), ("Agregar cada producto", "14 ms"), ("Lo más lento", "31 ms")]) + aviso("ok", "La caja responde rápido con un ticket largo.", "") + fila(btn("Probar de nuevo", "sec"), al="center") + nota("Arma un ticket de 50 productos de mentira para ver si la pantalla se pone lenta. No toca las ventas."), title="Prueba con un ticket largo")
    rows = [("Impresora", "Conectada", "ok"), ("Cajón", "Responde", "ok"), ("Internet", "Conectado", "ok"), ("Mercado Pago", "1 cuenta para revisar", "err"), ("ARCA", "Producción · conectado", "ok"), ("Google Drive", "Conectado", "ok"), ("Reloj de la PC", "En hora", "ok"), ("Última copia", "21/12 20:31", "ok"), ("Disco", "Quedan 41 GB libres", "ok"), ("Batería (UPS)", "No se detecta", "at"), ("Versión del sistema", "1.6.0", "info")]
    eq = panel(tabla([("Qué", None, "l"), ("Cómo está", 230, "l")], [[a, estado(b, k)] for a, b, k in rows], None, 36, "Equipo") + fila(btn("Revisar todo de nuevo", "sec"), btn("Imprimir el diagnóstico", "sec", "printer"), al="center") + nota("Si llamás a quien te instaló el sistema, leele esta tabla. El sistema se actualiza por terminal y siempre se puede volver a la versión anterior."), title="Cómo está todo", right=NUEVO, w=440)
    return C("Diagnóstico", 8, col(f'<div style="flex: none; display: flex; gap: 12px">{lec}{tec}</div>', mem) + eq, pie=False)


# ---------- Primer arranque (sin riel)
def pantalla(titulo, inner, w=560):
    body = f'<div style="flex: 1; display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 18px; background: {BG}"><div style="font-size: 22px; font-weight: 900; color: {NAVY}">El Molino</div>{inner}</div>'
    return page(f"Sistema · {titulo} · 1920", W, body, BG, INK, h=H, zoom=Z)


def pasos_html(i):
    out = ""
    for k, t in enumerate(["Tu local", "Cobros", "Usuarios", "Productos"]):
        if k < i: c, m = f"background: {GREEN}; color: #fff; border: 2px solid {GREEN}", icon("check", 14, sw=3)
        elif k == i: c, m = f"background: {NAVY}; color: #fff; border: 2px solid {NAVY}", str(k + 1)
        else: c, m = f"background: #fff; color: {INK2}; border: 2px solid {BORDE}", str(k + 1)
        out += f'<div style="display: flex; align-items: center; gap: 8px; font-size: 13.5px; font-weight: {700 if k == i else 500}; color: {INK if k <= i else INK2}"><span style="width: 26px; height: 26px; border-radius: 13px; display: flex; align-items: center; justify-content: center; font-weight: 800; font-size: 13px; {c}">{m}</span>{t}{" · listo" if k < i else ""}</div>'
        if k < 3: out += f'<span style="flex: 1; height: 2px; background: {GREEN if k < i else LINE}"></span>'
    return f'<div style="display: flex; align-items: center; gap: 10px">{out}</div>'


def primer_pin(_):
    inner = panel(f'<div style="display: flex; align-items: center; gap: 10px"><span style="font-size: 20px; font-weight: 800">Bienvenido. Empecemos por tu PIN.</span></div><div style="font-size: 14px; color: {INK2}">Es el PIN del Dueño: autoriza descuentos, devoluciones y cambios de configuración. No lo compartas con los cajeros.</div>' + fila(field("Tu nombre", "Carlos", fid="pn")) + f'<div style="display: flex; gap: 24px">{pinbox("PIN de 4 a 8 números", 4)}{pinbox("Repetilo", 2)}</div>'
                  + nota("Errores: «Los dos PIN no coinciden.» · «El PIN tiene de 4 a 8 números.» Esta pantalla aparece una sola vez, mientras el Dueño no tiene PIN; después el PIN se cambia desde Configuración.") + fila(SP, btn("Crear el PIN y seguir", "pri", None, 40), al="center"), flex="none", w=520, pad=22, gap=14)
    return pantalla("Primer arranque", inner)


def primeros(_):
    paso = (f'<div style="font-size: 18px; font-weight: 800">Cómo vas a cobrar</div><div style="font-size: 14px; color: {INK2}">El efectivo ya está listo. Lo demás se puede sumar ahora o después, desde Configuración.</div>'
            + "".join(f'<div style="display: flex; align-items: center; gap: 12px; border: 1px solid {LINE}; border-radius: 8px; padding: 10px 12px"><div style="flex: 1"><div style="font-weight: 700">{t}</div><div style="font-size: 12.5px; color: {INK2}">{d}</div></div>{e}</div>' for t, d, e in (("Efectivo", "No necesita nada.", estado("Listo", "ok")), ("Fiado", "Cuenta corriente de clientes, con límite.", estado("Prendido", "ok")), ("Mercado Pago", "QR, transferencias y tarjeta con Point.", btn("Conectar", "sec", None, 32)), ("Tarjeta a mano", "Cobrás en tu posnet y anotás el cupón.", btn("Agregar", "sec", None, 32)), ("Facturar desde el sistema", "Necesita el certificado de ARCA.", btn("Configurar", "sec", None, 32))))
            + aviso("ok", "Encontramos una impresora de tickets conectada.", "", "Imprimir una prueba") + nota("Sin impresora: «No encontramos la impresora. Revisá que esté prendida y con el cable puesto.» Se puede seguir igual.")
            + fila(btn("Volver", "sec", None, 40), SP, btn("Saltar por ahora", "ghost", None, 40), btn("Seguir", "pri", None, 40), al="center"))
    inner = f'<div style="width: 760px">{pasos_html(1)}</div>' + panel(paso, flex="none", w=760, pad=22, gap=12) + f'<div style="font-size: 13px; color: {INK2}">Paso 2 de 4 · Podés vender sin terminar estos pasos. Los que saltes quedan avisados en Hoy.</div>'
    return pantalla("Primeros pasos", inner)


def primeros_productos(_):
    op = lambda t, d, b, k="sec": f'<div style="flex: 1; border: 1px solid {LINE}; border-radius: 8px; padding: 14px; display: flex; flex-direction: column; gap: 8px"><div style="font-weight: 800; font-size: 15px">{t}</div><div style="font-size: 13px; color: {INK2}; flex: 1">{d}</div>{btn(b, k, None, 36, "justify-content: center")}</div>'
    paso = (f'<div style="font-size: 18px; font-weight: 800">Tus productos</div><div style="font-size: 14px; color: {INK2}">Elegí cómo empezar. Se pueden combinar.</div><div style="display: flex; gap: 12px">'
            + op("Traerlos de StarPOS", "Subís el archivo que exporta StarPOS y revisás lo que trae antes de guardar.", "Elegir el archivo") + op("Subir una lista", "Una planilla guardada como CSV, con una columna «nombre» y otra «precio».", "Elegir la planilla") + op("Cargarlos al vender", "Cuando escaneás algo que no está, lo cargás ahí mismo en 10 segundos.", "Empezar así") + op("Cargarlos a mano", "Desde Productos, uno por uno o por lote.", "Ir a Productos") + '</div>'
            + aviso("ok", "Se trajeron 3.812 productos de StarPOS.", "41 quedaron para revisar (códigos repetidos o sin precio).", "Revisar los 41") + aviso("at", "lista-verduleria.csv: 24 productos cargados, 1 con error.", "Fila 4: falta el precio. Subir el mismo archivo otra vez no duplica nada.", "Ver el error") + fila(btn("Volver", "sec", None, 40), SP, btn("Terminar", "pri", "check", 40), al="center"))
    inner = f'<div style="width: 760px">{pasos_html(3)}</div>' + panel(paso, flex="none", w=760, pad=22, gap=12) + f'<div style="font-size: 13px; color: {INK2}">Paso 4 de 4</div>'
    return pantalla("Primeros pasos · productos", inner)


def emparejar(_):
    a = panel(f'<div style="font-size: 20px; font-weight: 800">Emparejar esta pantalla</div><div style="font-size: 14px; color: {INK2}">Es la primera vez que esta pantalla se conecta con el sistema. Poné el PIN del Dueño para habilitarla.</div>' + pinbox("PIN del Dueño", 3)
              + fila(SP, btn("Emparejar", "pri", "lock", 40), al="center"), flex="none", w=440, pad=22, gap=14)
    b = panel(f'<div style="font-size: 20px; font-weight: 800">Emparejar esta pantalla</div>' + aviso("err", "Ese PIN no es el del Dueño.", "Te quedan 3 intentos. Al quinto hay que esperar 5 minutos.") + pinbox("PIN del Dueño", 0, True)
              + nota("Otros avisos: «No se puede conectar con el sistema. Fijate que el programa esté abierto.» · «Demasiados intentos. Esperá 5 minutos.»") + fila(SP, btn("Emparejar", "pri", "lock", 40), al="center"), flex="none", w=440, pad=22, gap=14)
    return pantalla("Emparejar esta pantalla", f'<div style="display: flex; gap: 24px; align-items: flex-start">{a}{b}</div>')


GRUPOS = [
    ("Asistente", [("Asistente", asistente), ("Boleta-y-respondiendo", asistente_boleta), ("Asistente-estados", asistente_estados)]),
    ("Configuración · local, caja y reglas", [("Local-y-equipos", local), ("Caja-y-teclas", teclas), ("Fiado-precios-y-stock", fiado_precios)]),
    ("Configuración · cobros y facturación", [("Cuentas-de-cobro", cuentas), ("Cuenta-para-revisar", cuenta_mal), ("Conectar-Mercado-Pago", cuenta_conectar), ("Facturacion-y-tope", fiscal), ("Certificado-estados", certificado)]),
    ("Configuración · usuarios, copias, IA y diagnóstico", [("Usuarios-y-PIN", usuarios), ("Usuario-nuevo-y-PIN", usuario_nuevo), ("Copias-de-seguridad", copias), ("Recuperar-copia", recuperar), ("Conectar-Drive", copias_conectar), ("Asistente-e-IA", ia), ("Diagnostico", diagnostico)]),
    ("Primer arranque", [("Primer-PIN", primer_pin), ("Primeros-pasos", primeros), ("Primeros-pasos-productos", primeros_productos), ("Emparejar", emparejar)]),
]
