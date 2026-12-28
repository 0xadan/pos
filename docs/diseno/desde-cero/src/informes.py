"""Tanda 3g · Hoy, facturas pendientes, cobros recibidos, conciliación e informes."""
from gestion import *

TF = ["Pendientes · 4", "Ventas sin factura · 2"]
TB = ["Cobros recibidos · 2", "Conciliación del mes"]
TI = ["Ventas", "Ganancia", "Mapa de productos", "Mermas", "Movimientos de caja", "Auditoría", "Precios sin cambiar"]


def num(n, t, d="", k="ok", a="", big_=26):
    return f'<div style="flex: 1; min-width: 0; border: 1px solid {LINE}; border-radius: 8px; background: #fff; padding: 9px 14px; display: flex; align-items: center; gap: 10px"><div style="flex: 1; min-width: 0"><div style="font-size: 12.5px; font-weight: 700; color: {INK2}; {NW}">{t}</div><div style="display: flex; align-items: baseline; flex-wrap: wrap; column-gap: 8px"><span style="font-size: {big_}px; font-weight: 900; letter-spacing: -0.02em; white-space: nowrap">{n}</span>{estado(d, k) if d else ""}</div></div>{a}</div>'


def renglon(kind, titulo, texto, accion):
    """Aviso sin caja propia, para listas dentro de un panel."""
    return f'<div style="display: flex; align-items: center; gap: 10px; min-height: 44px; padding: 4px 0; {ROW}"><span style="flex: 1; min-width: 0"><span style="display: block; font-weight: 700">{estado(titulo, kind)}</span><span style="display: block; font-size: 12.5px; color: {INK2}; padding-left: 20px">{texto}</span></span>{btn(accion, "sec", None, 30)}</div>'


def nums(*xs):
    return '<div style="flex: none; display: flex; gap: 12px">' + "".join(xs) + '</div>'


def barras(vals, labs, h=150, sel_i=None, fmt=None):
    m = max(vals)
    out = ""
    for i, (v, l) in enumerate(zip(vals, labs)):
        out += f'<div style="flex: 1; display: flex; flex-direction: column; align-items: center; justify-content: flex-end; gap: 3px; font-size: 11px; color: {INK2}"><b style="color: {INK}; font-size: 11px">{fmt(v) if fmt else v}</b><span style="width: 100%; max-width: 46px; height: {max(3, int(v / m * (h - 40)))}px; background: {NAVY if i == sel_i else "#A9BBD6"}; border-radius: 3px 3px 0 0"></span>{l}</div>'
    return f'<div role="img" aria-label="Gráfico de barras" style="flex: none; height: {h}px; display: flex; align-items: stretch; gap: 8px; padding: 0 4px; border-bottom: 1px solid {LINE}">{out}</div>'


def hbar(rows, w=160):
    m = max(v for _, v, _ in rows)
    return "".join(f'<div style="display: flex; align-items: center; gap: 10px; height: 30px; {ROW}"><span style="flex: 1; min-width: 0; {NW}">{n}</span><span style="width: {w}px; height: 10px; background: {BG}; border-radius: 3px; overflow: hidden"><span style="display: block; width: {int(v / m * 100)}%; height: 100%; background: {NAVY}"></span></span><b style="width: 90px; text-align: right">{t}</b></div>' for n, v, t in rows)


def periodo(v="Este mes"):
    return sel("", v, w=170) + btn("Descargar planilla", "sec", None, 34) + btn("Imprimir", "sec", "printer", 34)


# ---------- Hoy
def hoy_c(falla=False):
    resolver = panel(renglon("err", "1 factura rechazada por ARCA.", "Venta 1.281 · $15.300.", "Ir a Facturas") + renglon("err", "2 cobros de Mercado Pago para revisar.", "$12.500 y $4.300, sin venta.", "Ir a Cobros") + renglon("err", "1 pago vencido.", "Distribuidora Sur · $48.000.", "Ir a Pagos"), title="Hay que resolver · 3", flex="none", gap=0)
    cuenta = panel(renglon("at", "El Molino va por el 92 % del tope anual.", "Conviene cobrar con otra cuenta.", "Ir a Facturación") + renglon("at", "18 productos para reponer.", "6 son de Distribuidora Sur.", "Ir a Reposición") + renglon("at", "3 clientes con la deuda vencida.", "Avisales por WhatsApp.", "Ir a Deudores") + renglon("at", "Hace 3 días que no se sube la copia a Google Drive.", "Revisá la conexión.", "Ir a Copias"), title="Para tener en cuenta · 4", gap=0)
    mas = panel((aviso("err", "No se pudo cargar lo más vendido.", "El resto de la pantalla anda igual.", "Probar de nuevo") if falla else hbar([("Pan francés", 62, "$48.300"), ("Coca-Cola 2,25 L", 55, "$43.450"), ("Jamón cocido Paladini", 49, "$38.740"), ("Queso cremoso", 40, "$31.360"), ("Yerba Playadito 1 kg", 33, "$27.900"), ("Tomate redondo", 25, "$19.200"), ("Leche La Serenísima 1 L", 22, "$16.650"), ("Facturas", 18, "$14.100")])), title="Lo más vendido hoy")
    pagos = panel(tabla([("Vence", 122, "l"), ("A quién", None, "l"), ("Importe", 92, "r")], [[estado("Vencido 15/12", "err"), "Distribuidora Sur", "$48.000"], [estado("Hoy", "at"), "Alquiler del local", "$35.000"], ["29/12", "Distribuidora Sur", "$237.097,20"], ["30/12", "Frigorífico Paladini", "$212.900"]], None, 34, "Pagos") + fila(btn("Ver la agenda", "sec", None, 30)), title="Pagos de esta semana", flex="none")
    sem = panel(barras([612, 655, 702, 688, 735, 0, 0], ["Jue", "Vie", "Sáb", "Lun", "Hoy", "Mié", "Jue"], 150, 4, lambda v: f"${v} mil" if v else "—") + nota("Los últimos días abiertos. El domingo no abrís."), title="Cómo viene la semana", flex="none")
    top = nums(num("$735.050", "Vendido hoy · 75 ventas", "+6,8 % que el martes pasado"), num("≈&nbsp;$198.400", "Ganancia de hoy", "estimada", "at"), num("$391.450", "Cobrado sin efectivo", "31 cobros · 53 %", "info"), num("$267.500", "Efectivo en el cajón", "", "ok", btn("Ver el turno", "sec", None, 30)))
    return (f'{top}<div style="flex: 1; min-height: 0; display: flex; gap: 12px"><div style="flex: 1.15; min-width: 0; display: flex; flex-direction: column; gap: 12px">{resolver}{cuenta}</div>'
            f'<div style="flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 12px">{sem}{mas}</div><div style="flex: none; width: 380px; display: flex; flex-direction: column; gap: 12px">{pagos}'
            + panel(tabla([("Producto", None, "l"), ("Quedan", 70, "r")], [["Fanta 1,5 L", estado("5 u.", "err")], ["Schweppes tónica 1,5 L", estado("3 u.", "err")], ["Leche La Serenísima 1 L", "8 u."], ["Yerba Playadito 1 kg", "6 u."], ["Queso cremoso", "2,1 kg"]], None, 34, "Para reponer") + fila(btn("Ver los 18 para reponer", "sec", None, 30)), title="Para reponer") + '</div></div>')


def hoy(_): return G("Hoy", "Hoy", "Hoy", f'{SP}<span style="font-size: 13px; color: {INK2}">Martes 22 de diciembre · actualizado 20:05</span>{btn("Actualizar", "sec", None, 34)}', hoy_c(), col=True)
def hoy_falla(_): return G("Un bloque no cargó", "Hoy", "Hoy", f'{SP}<span style="font-size: 13px; color: {INK2}">Martes 22 de diciembre · actualizado 20:05</span>{btn("Actualizar", "sec", None, 34)}', hoy_c(True), col=True)


# ---------- Facturas pendientes
FA = [("Factura C", "Venta 1.281 · hoy 16:40", "El Molino · Punto de venta 3", "$15.300", "Rechazada: el DNI del cliente no es válido", "err", "Corregir y reenviar"), ("Factura C", "Venta 1.284 · hoy 19:52", "El Molino · Punto de venta 3", "$20.632,50", "En trámite: esperando a ARCA", "t", "Reintentar ahora"),
      ("Factura C", "Cobro recibido · hoy 18:10", "Verdulería · Punto de venta 2", "$12.500", "Trabada: espera a la anterior", "at", "Ver por qué"), ("Nota de crédito C", "Devolución · venta 1.170 · 12/12", "El Molino · Punto de venta 3", "$1.500", "Lleva más de 24 horas sin salir", "at", "Reintentar ahora")]


def facturas_c():
    t = tabla([("Comprobante", 140, "l"), ("Por qué se hizo", None, "l"), ("Negocio", 210, "l"), ("Importe", 100, "r"), ("Qué pasa", 310, "l"), ("", 170, "r")], [[f"<b>{c}</b>", o, n, m, estado(e, k), btn(a, "sec", None, 30)] for i, (c, o, n, m, e, k, a) in enumerate(FA)], 0, 44, "Facturas pendientes")
    det = panel(kv([("Comprobante", "Factura C · número reservado 0003-00001913"), ("Cliente", "DNI 2845112 · Consumidor final"), ("Lo que dijo ARCA", "«El número de documento no es válido»"), ("Intentos", "1 · hoy 16:40")])
                + aviso("info", "Hasta resolverla, las facturas siguientes de El Molino · Punto de venta 3 esperan.", "Las ventas se siguen cobrando normal.")
                + fila(btn("Descartar la factura", "danger"), SP, btn("Copiar los datos", "sec"), btn("Corregir y reenviar", "pri")) + nota("«Copiar los datos» lleva también el código de ARCA (10015), para el contador. Corregir, descartar y destrabar piden el PIN del Dueño y un motivo. Una nota de crédito rechazada se reenvía, no se descarta. A los 5 días sin salir pasa a «Vencida» y traba su serie."), title="Venta 1.281 · rechazada", flex="none")
    return panel(aviso("at", "Hay 4 comprobantes sin salir.", "El más viejo es del 12/12.") + t, title="Comprobantes sin terminar", flex="none") + det


def facturas(_): return G("Facturas pendientes", "Facturas", "Facturas", tabs(TF, 0, btn("Actualizar", "sec", None, 34)), facturas_c(), col=True)


def factura_corregir(_):
    m = modal("Corregir y reenviar", f'<span style="font-size: 14px">Factura C por <b>$15.300</b> · venta 1.281 · El Molino</span>' + aviso("err", "ARCA la rechazó:", "el número de documento no es válido.")
              + fila(sel("Documento", "DNI", w=110), field("Número", "28.451.120", fid="fd"), sel("Condición frente al IVA", "Consumidor final", flex="1.4")) + fila(field("Motivo de la corrección", "Faltaba un dígito del DNI", fid="fm")) + pin_row("Corregir una factura rechazada pide el PIN del Dueño.")
              + nota("Se manda con el mismo número reservado. Mientras se envía: «Consultando a ARCA…» y no se puede cerrar la ventana."), SP + btn("Volver", "sec") + btn("Reenviar a ARCA", "pri", "check"), 600)
    return G("Corregir y reenviar", "Facturas", "Facturas", tabs(TF, 0, btn("Actualizar", "sec", None, 34)), facturas_c(), m, col=True)


def factura_conflicto(_):
    t = tabla([("", 150, "l"), ("En ARCA", None, "l"), ("En tu sistema", None, "l")], [["Número", "0003-00001913", "0003-00001913"], ["Importe", estado("$15.800", "err"), "$15.300"], ["Fecha", "22/12/2026", "22/12/2026"], ["Cliente", "DNI 28.451.120", "DNI 28.451.120"]], None, 32, "Comparación")
    m = modal("ARCA tiene otra cosa con ese número", f'<span style="font-size: 14px">El número <b>0003-00001913</b> ya figura en ARCA, pero con datos distintos. No se reenvía sola para no duplicar.</span>' + t
              + aviso("at", "La serie El Molino · Punto de venta 3 queda trabada hasta que lo resuelvas.", "Las demás series siguen facturando.") + f'<div><div style="font-size: 12px; font-weight: 600; color: {INK2}">¿Esta factura ya está hecha en ARCA?</div><div style="display: flex; flex-direction: column; gap: 4px">{radio("No", True, "queda como rechazada y suelta el número; después la reenviás o la descartás")}{radio("Sí, con otro número", False, "poné el número que le dio ARCA y queda facturada")}</div></div>' + fila(field("Motivo", "", flex="1.6", fid="cm"), field("Número en ARCA (solo si ya está)", "", fid="cn")) + pin_row("Destrabar una serie pide el PIN del Dueño y queda registrado.")
              + nota("Si no sabés qué pasó, mandale esta pantalla a tu contador antes de destrabar. Errores con «Sí»: «Ese número ya lo usa otra factura.» · «ARCA no tiene ese número.» · «Ese número en ARCA es de otra factura.» · «No se pudo consultar a ARCA. Probá de nuevo.»"), btn("Copiar los datos", "sec") + SP + btn("Volver", "sec") + btn("Destrabar la serie", "danger"), 660)
    return G("Conflicto de número", "Facturas", "Facturas", tabs(TF, 0, btn("Actualizar", "sec", None, 34)), facturas_c(), m, col=True)


def facturas_vacio(_):
    sv = tabla([("Venta", 180, "l"), ("Medio", 200, "l"), ("Importe", 100, "r"), ("Por qué no tiene factura", None, "l"), ("", 150, "r")], [["1.277 · hoy 15:12", "Transferencia · MP Verdulería", "$8.400", estado("El negocio no tiene punto de venta cargado", "at"), btn("Ir a Configuración", "sec", None, 30)], ["1.240 · 21/12 11:03", "Tarjeta a mano · Posnet", "$22.150", estado("Se descartó el 21/12 · «cobro duplicado»", "off"), btn("Ver la venta", "sec", None, 30)]], None, 44, "Ventas sin factura")
    return G("Todo en orden y ventas sin factura", "Facturas", "Facturas", tabs(["Pendientes", "Ventas sin factura · 2"], 0, btn("Actualizar", "sec", None, 34)), panel(vacio("check", "Todas las facturas salieron.", "No hay nada pendiente con ARCA. Última revisión: hoy 20:05."), title="Comprobantes sin terminar", flex="1")
             + panel(t_ := sv + nota("Son ventas con pago digital que deberían tener factura y no la tienen. Sin internet, esta pantalla muestra lo último que se supo y avisa: «Sin internet: las facturas esperan y salen solas cuando vuelva.»"), title="Ventas sin factura · 2", flex="none"), col=True)


# ---------- Cobros recibidos
CR = [("Hoy 18:10", "MP Verdulería", "Transferencia de Juan P.", "$12.500", "Para revisar: no coincide con ninguna venta", "err", ("Facturar", "No es venta")), ("Hoy 17:32", "MP Local", "Pago con QR de Laura M.", "$4.300", "Para revisar: el monto no es el de la venta 1.279", "err", ("Facturar", "No es venta")),
      ("Hoy 16:05", "MP Local", "Transferencia de Marta G.", "$20.632,50", "De la venta 1.284 · facturado", "ok", ()), ("Hoy 13:48", "MP Local", "Pago con QR", "$9.100", "Factura pedida: esperando a ARCA", "t", ()), ("Hoy 11:20", "MP Verdulería", "Transferencia de Luis R.", "$30.000", "No es venta · lo marcó Carlos", "off", ("Volver a revisar",)),
      ("Hoy 10:02", "MP Local", "Pago con Point", "$34.308,40", "De la venta 1.262 · facturado", "ok", ()), ("Ayer 19:40", "MP Local", "Transferencia de Ana S.", "$6.700", "Facturado sin venta · Factura C 0003-00001902", "ok", ("Nota de crédito",)), ("Ayer 18:15", "MP Verdulería", "Pago con QR de Pedro L.", "$3.200", "De la venta 1.231 · facturado", "ok", ())]


def cobros_c(estado_mp="ok"):
    t = tabla([("Cuándo", 90, "l"), ("Cuenta", 120, "l"), ("Operación", 110, "l"), ("Qué es", 200, "l"), ("Importe", 100, "r"), ("Estado", None, "l"), ("", 200, "r")], [[f, c, f"#{98412077 - 131 * CR.index((f, c, q, m, e, k, acc))}", q, f"<b>{m}</b>", estado(e, k), f'<span style="display: inline-flex; gap: 6px">{"".join(btn(a, "pri" if (a == "Facturar" and f == "Hoy 18:10") else "sec", None, 28) for a in acc)}</span>'] for f, c, q, m, e, k, acc in CR], 0, 42, "Cobros recibidos")
    av = {"ok": aviso("at", "2 cobros para revisar.", "Entraron a Mercado Pago y no coinciden con ninguna venta."), "off": aviso("off", "Sin conexión con Mercado Pago.", "Se muestra lo último que se supo, de las 18:10. Se actualiza solo cuando vuelva."),
          "rech": aviso("err", "Mercado Pago rechazó la conexión de «MP Verdulería».", "Hay que volver a conectarla.", "Ir a Configuración")}[estado_mp]
    return (nums(num("$120.740,90", "Entró hoy a Mercado Pago · 6 cobros"), num("2", "Para revisar", "$16.800", "err"), num("Activa", "Facturación automática · MP Local", "", "ok", btn("Pausar", "sec", "lock", 30), 20))
            + panel(av + fila(buscar("Buscar por nombre o importe"), filtros(["Todos", "Para revisar", "Facturados", "No es venta"], 0), sel("", "Todas las cuentas", w=180), sel("", "Hoy y ayer", w=140), al="center") + t
                    + nota("El nombre aparece cuando Mercado Pago lo informa; si no, queda solo el medio. Un cobro que coincide con una venta se resuelve solo. «Facturar» pide confirmar. «Nota de crédito» y «Pausar» piden el PIN del Dueño. Con la facturación en pausa no se factura nada hasta reanudar.")))


def cobros(_): return G("Cobros recibidos", "Cobros", "Cobros", tabs(TB, 0, f'<span style="font-size: 13px; color: {INK2}">Actualizado hace 40 segundos</span>' + btn("Actualizar", "sec", None, 34)), cobros_c(), col=True, quien="Ana · Cajero")
def cobros_sin(_): return G("Sin conexión con Mercado Pago", "Cobros", "Cobros", tabs(TB, 0, btn("Actualizar", "sec", None, 34)), cobros_c("off"), col=True, quien="Ana · Cajero")


def cobro_facturar(_):
    m1 = modal("¿Facturar este cobro?", kv([("Cobro", "Transferencia de Juan P. · hoy 18:10"), ("Cuenta", "Mercado Pago · Verdulería"), ("Importe", "$12.500")], True) + aviso("info", "Sale una Factura C a Consumidor Final por $12.500,", "con el CUIT de Verdulería (20-30111222-7).")
               + nota("Una vez pedida no se puede deshacer; si fue un error, se hace una nota de crédito."), SP + btn("Volver", "sec") + btn("Facturar $12.500", "pri", "check"), 420)
    m2 = modal("No es una venta", f'<span style="font-size: 14px">Transferencia de Juan P. · <b>$12.500</b></span>' + nota("No se factura y deja de aparecer en «Para revisar». Se puede volver a revisar."), SP + btn("Volver", "sec") + btn("Marcar que no es venta", "sec", "check"), 350)
    m3 = modal("Puede ser un pago que ya anotaste", kv([("Cobro", "Transferencia de Marta G. · hoy 17:02"), ("Importe", "$8.200")], True) + aviso("at", "Hoy 17:05 anotaste un pago de Marta Gómez por $8.200.", "Si es el mismo, ya está contado en su cuenta: facturarlo acá lo facturaría dos veces.")
               + nota("Así se ve cuando el cobro está marcado «Puede ser un pago que ya anotaste» en la lista. Facturar pide confirmarlo acá."), SP + btn("No facturar", "sec") + btn("Facturar igual", "danger"), 400)
    return G("Facturar o marcar que no es venta", "Cobros", "Cobros", tabs(TB, 0, btn("Actualizar", "sec", None, 34)), cobros_c(), m1 + m2 + m3, col=True, quien="Ana · Cajero")


def cobro_nc(_):
    m1 = modal("Hacer la nota de crédito", kv([("Factura", "C 0003-00001902 · ayer 19:40"), ("Cobro", "Transferencia de Ana S."), ("Importe", "$6.700")], True) + fila(field("Motivo", "Era un préstamo, no una venta", fid="nm")) + pin_row("La nota de crédito de un cobro pide el PIN del Dueño.")
               + nota("Anula la factura por el total. No devuelve la plata: eso se hace en Mercado Pago."), SP + btn("Volver", "sec") + btn("Hacer la nota de crédito", "danger"), 500)
    m2 = modal("Pausar la facturación automática", f'<span style="font-size: 14px">Mientras esté en pausa, los cobros sin venta <b>no se facturan</b> y quedan esperando.</span>' + nota("La pausa es por cuenta: esta es la de <b>MP Local</b>.") + pin_row("Pausar y reanudar piden el PIN del Dueño."), SP + btn("Volver", "sec") + btn("Pausar", "pri", "lock"), 440)
    return G("Nota de crédito y pausa", "Cobros", "Cobros", tabs(TB, 0, btn("Actualizar", "sec", None, 34)), cobros_c(), m1 + m2, col=True)


def conciliacion(_):
    cuit = lambda n, c, f, d, t, dif: panel(kv([("Facturado en diciembre", f), ("Cobrado con medios digitales", d), ("Sin facturar", dif, RED)], True) + f'<div><div style="display: flex; font-size: 12.5px; font-weight: 600"><span style="flex: 1">Tope anual</span>{estado(t + " %", "at" if int(t) > 85 else "ok")}</div><div style="height: 10px; background: {BG}; border: 1px solid {LINE}; border-radius: 5px; overflow: hidden; margin-top: 4px"><div style="width: {t}%; height: 100%; background: {AMB if int(t) > 85 else NAVY}"></div></div></div>', title=f"{n} · CUIT {c}", flex="1")
    sub = seg(["Para revisar · 2", "Monto distinto · 0", "Facturado en otro mes · 3", "Anuladas · 1", "Devoluciones · 4", "Última consulta a Mercado Pago"], 0, True)
    t = tabla([("Fecha", 90, "l"), ("Qué es", None, "l"), ("Negocio", 130, "l"), ("Importe", 100, "r"), ("Qué falta", 320, "l"), ("", 150, "r")], [["22/12 18:10", "Cobro en MP Verdulería · transferencia de Juan P.", "Verdulería", "$12.500", estado("Cobrado y sin facturar", "err"), btn("Ir a Cobros", "sec", None, 28)], ["22/12 17:32", "Cobro en MP Local · QR de Laura M.", "El Molino", "$4.300", estado("Cobrado y sin facturar", "err"), btn("Ir a Cobros", "sec", None, 28)]], None, 42, "Para revisar")
    return G("Conciliación del mes", "Cobros", "Cobros", tabs(TB, 1, sel("", "Todos los CUIT", w=160) + sel("", "Diciembre 2026", w=160) + btn("Planilla", "sec", None, 34) + btn("Descargar el paquete para el contador", "pri", None, 34)),
             f'<div style="flex: none; display: flex; gap: 12px">{cuit("El Molino", "27-18456789-3", "$4.812.300", "$4.816.600", "92", "$4.300")}{cuit("Verdulería", "20-30111222-7", "$1.240.750", "$1.253.250", "31", "$12.500")}</div>'
             + panel(sub + t + nota("Solo para mirar, con lo ya guardado: anda sin internet y no consulta a nadie. Cada fila lleva a donde se resuelve. Lo facturado tiene que dar igual a lo cobrado con medios digitales. Mes sin diferencias: «Diciembre cierra: todo lo cobrado está facturado.»"), title="Lo que no cierra", flex="none") + panel(tabla([("Medio", None, "l"), ("Cobros", 80, "r"), ("Cobrado", 120, "r"), ("Facturado", 120, "r"), ("Sin facturar", 110, "r")], [["Transferencia", "412", "$2.890.150", "$2.877.650", estado("$12.500", "err")], ["QR", "288", "$1.269.000", "$1.264.700", estado("$4.300", "err")], ["Tarjeta con Point", "190", "$1.402.300", "$1.402.300", "$0"], ["Tarjeta a mano", "61", "$508.400", "$508.400", "$0"], ["<b>Total</b>", "<b>951</b>", "<b>$6.069.850</b>", "<b>$6.053.050</b>", "<b>$16.800</b>"]], None, 36, "Por medio") + nota("El efectivo y el fiado no entran: no se facturan salvo que lo pidas."), title="Diciembre por medio de pago", right=NUEVO, flex="none"), col=True)


# ---------- Informes
def ti(i, right=None, cajero=False):
    return tabs(["Ventas", "Mermas"] if cajero else TI, i, right if right is not None else periodo())


def ventas(_):
    dias = [612, 655, 0, 702, 688, 590, 640, 671, 698, 0, 744, 701, 615, 650, 690, 720, 0, 781, 735]
    labs = ["4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15", "16", "17", "18", "19", "20", "21", "22"]
    g = panel(barras(dias, labs, 190, 18, lambda v: v if v else "") + nota("En miles de pesos por día. Los domingos no abrís."), title="Vendido por día", flex="none")
    med = panel(hbar([("Efectivo", 5120, "$5.120.400"), ("Transferencia", 2890, "$2.890.150"), ("Tarjeta", 1910, "$1.910.700"), ("QR", 1270, "$1.269.000"), ("Fiado", 502, "$502.300")], 120), title="Por medio de pago")
    rub = panel(hbar([("Almacén", 6050, "$6.050.200"), ("Fiambrería", 2710, "$2.710.900"), ("Verdulería", 1890, "$1.890.450"), ("Panadería", 1041, "$1.041.000")], 120), title="Por rubro")
    prod = panel(tabla([("Producto", None, "l"), ("Vendido", 90, "r"), ("Importe", 100, "r")], [["Pan francés", "412 kg", "$1.153.600"], ["Coca-Cola 2,25 L", "268 u.", "$1.058.600"], ["Jamón cocido Paladini", "61 kg", "$908.900"], ["Queso cremoso", "78 kg", "$764.400"], ["Yerba Playadito 1 kg", "142 u.", "$660.300"], ["Leche La Serenísima 1 L", "310 u.", "$573.500"], ["Tomate redondo", "205 kg", "$492.000"]], None, 32, "Productos") + fila(btn("Ver todos los productos", "sec", None, 30)), title="Lo más vendido", flex="1.3")
    return G("Ventas", "Informes", "Informes", ti(0, cajero=True), nums(num("$11.692.550", "Vendido en diciembre, contra noviembre", "+8,4 %"), num("1.214", "Ventas"), num("$9.631", "Ticket promedio", "+3,1 %"), num("$615.397", "Promedio por día abierto"), num("18 a 20 h", "Hora pico", "31 % de las ventas", "info")) + g
             + f'<div style="flex: 1; min-height: 0; display: flex; gap: 12px">{med}{rub}{prod}</div>', col=True, quien="Ana · Cajero")


def ventas_vacio(_):
    return G("Sin ventas en el período", "Informes", "Informes", ti(0, periodo("Del 25/12 al 25/12"), cajero=True), panel(vacio("info", "No hubo ventas en ese período.", "Probá con otras fechas.", btn("Ver este mes", "sec", None, 34))), quien="Ana · Cajero")


def ganancia(_):
    t = tabla([("Producto", None, "l"), ("Vendido", 110, "r"), ("Costo", 150, "r"), ("Comisiones", 100, "r"), ("Ganancia", 110, "r"), ("Margen", 70, "r")], [["Pan francés", "$1.153.600", "$576.800", "$9.200", "<b>$567.600</b>", "49 %"], ["Jamón cocido Paladini", "$908.900", "$597.800", "$14.100", "<b>$297.000</b>", "33 %"], ["Coca-Cola 2,25 L", "$1.058.600", "$804.200", "$12.700", "<b>$241.700</b>", "23 %"], ["Queso cremoso", "$764.400", "$535.100", "$9.900", "<b>$219.400</b>", "29 %"],
               ["Yerba Playadito 1 kg", "$660.300", "$508.400", "$7.300", "<b>$144.600</b>", "22 %"], ["Verdulería (importe libre)", "$402.000", "≈ $221.100", "$3.100", "<b>≈ $177.800</b>", "≈ 44 %"], ["Leche La Serenísima 1 L", "$573.500", "$470.300", "$6.600", "<b>$96.600</b>", "17 %"], ["Tomate redondo", "$492.000", "$319.800", "$4.900", "<b>$167.300</b>", "34 %"], ["Facturas", "$310.000", "$139.500", "$2.800", "<b>$167.700</b>", "54 %"], ["Aceite Natura 900 ml", "$326.400", "$277.400", "$3.900", "<b>$45.100</b>", "14 %"], ["Fanta 1,5 L", "$176.900", estado("Sin costo", "at"), "$2.100", "—", "—"], ["Schweppes tónica 1,5 L", "$98.200", estado("Sin costo", "at"), "$1.200", "—", "—"]], None, 36, "Ganancia por producto")
    return G("Ganancia", "Informes", "Informes", ti(1), nums(num("≈&nbsp;$3.184.200", "Ganancia de diciembre", "estimada", "at"), num("$11.692.550", "Vendido"), num("27,2 %", "Margen"), num("$148.900", "Comisiones de Mercado Pago y tarjeta", "1,3 %", "info"))
             + panel(aviso("at", "La ganancia es estimada (≈):", "3 productos no tienen costo y lo vendido a importe libre usa el margen estimado del genérico.", "Ver los 3 sin costo") + fila(seg(["Por producto", "Por rubro"], 0, True), SP, al="center") + t
                     + nota("Las comisiones son las que cobró de verdad Mercado Pago. Con tarjeta a mano: «Falta cargar la comisión del posnet en Configuración.»"), title="De dónde sale"), col=True)


def mapa(_):
    def cuad(t, d, k, rows):
        return panel(nota(d) + "".join(f'<div style="display: flex; gap: 8px; height: 30px; align-items: center; {ROW}"><span style="flex: 1; min-width: 0; {NW}">{n}</span><span style="color: {INK2}; font-size: 12.5px">{x}</span></div>' for n, x in rows) + fila(btn("Ver los " + t.split("· ")[1], "sec", None, 28)), title=t, right=estado(*k), gap=6)
    a = cuad("Estrella · 38", "Se venden mucho y dejan buen margen. Que no falten.", ("Cuidar", "ok"), [("Pan francés", "412 kg · 49 %"), ("Jamón cocido Paladini", "61 kg · 33 %"), ("Queso cremoso", "78 kg · 29 %"), ("Facturas", "1.240 u. · 55 %")])
    b = cuad("Gancho · 52", "Se venden mucho y dejan poco. Traen gente: no subir de golpe.", ("Mirar el precio", "info"), [("Coca-Cola 2,25 L", "268 u. · 23 %"), ("Leche La Serenísima 1 L", "310 u. · 17 %"), ("Yerba Playadito 1 kg", "142 u. · 22 %"), ("Aceite Natura 900 ml", "96 u. · 15 %")])
    c = cuad("Inmovilizado · 61", "Casi no se venden y tienen stock. Plata parada: $412.300.", ("Liquidar o no reponer", "at"), [("Vino Trapiche Malbec", "2 u. · 14 en stock"), ("Atún La Campagnola", "3 u. · 22 en stock"), ("Shampoo Sedal 340 ml", "1 u. · 9 en stock"), ("Pilas Duracell AA ×2", "0 u. · 12 en stock")])
    d = cuad("A revisar · 17", "Pierden plata: lo que dejan no cubre el costo y la comisión.", ("Decidir", "err"), [("Fanta 1,5 L", "sin costo cargado"), ("Galletitas Rex", "11 u. · 9 %"), ("Arroz Gallo Oro 1 kg", "18 u. · 11 %"), ("Jugo Tang naranja", "24 u. · 8 %")])
    return G("Mapa de productos", "Informes", "Informes", ti(2, seg(["30 días", "60 días"], 0, True)), nums(num("168", "Productos con ventas o stock"), num("$412.300", "Plata parada en productos que no se mueven", "61 productos", "at"), num("38", "Estrellas", "23 %", "ok"))
             + f'<div style="flex: 1; min-height: 0; display: grid; grid-template-columns: 1fr 1fr; grid-template-rows: 1fr 1fr; gap: 12px">{a}{b}{c}{d}</div>', col=True)


def mermas(_):
    t = tabla([("Fecha", 90, "l"), ("Producto", None, "l"), ("Cantidad", 90, "r"), ("Costo", 100, "r"), ("Motivo", 200, "l"), ("Quién", 80, "l")], [["22/12", "Tomate redondo", "3,2 kg", "$4.160", "Vencido", "Ana"], ["21/12", "Yogur La Serenísima frutilla", "6 u.", "$4.380", "Vencido", "Ana"], ["20/12", "Huevos maple", "1 u.", "$5.200", "Roto", "Carlos"], ["19/12", "Banana", "4,5 kg", "$5.850", "Vencido", "Ana"], ["18/12", "Pan lactal Fargo", "3 u.", "$6.300", "Vencido", "Lucía"], ["15/12", "Jamón cocido Paladini", "0,6 kg", "$5.880", "Vencido", "Carlos"], ["12/12", "Coca-Cola 2,25 L", "2 u.", "$6.001,60", "Roto", "Ana"], ["10/12", "Lechuga", "2 u.", "$1.800", "Vencido", "Ana"], ["09/12", "Queso cremoso", "0,4 kg", "$2.740", "Uso del local", "Carlos"], ["05/12", "Facturas", "12 u.", "$1.350", "Vencido", "Lucía"]], None, 36, "Mermas")
    alta = panel(fila(buscar("Escaneá o buscá el producto", "Tomate redondo", True)) + fila(field("Cantidad", "1,800", suffix="kg", fid="mc")) + f'<div><div style="font-size: 12px; font-weight: 600; color: {INK2}">Motivo</div>{radio("Vencido", True)}{radio("Roto")}{radio("En mal estado")}{radio("Uso del local")}{radio("Otro", False, "se escribe el motivo")}</div>'
                 + kv([("Stock ahora", "12,4 kg"), ("Queda", "10,6 kg"), ("Se pierde (al costo)", "$2.340")], True) + SP + fila(btn("Dar de baja", "pri", "check", 40, "flex: 1; justify-content: center")) + nota("Resta el stock y queda registrado con tu usuario."), w=380, title="Dar de baja mercadería")
    return G("Mermas", "Informes", "Informes", ti(3), f'<div style="flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 12px">{nums(num("$43.661,60", "Perdido en diciembre, al costo", "0,3 % de lo vendido", "info"), num("$2.740", "De eso, uso del local"))}'
             + panel(t + nota("Vacío: «No se dio de baja mercadería en este período.»"), title="Lo que se dio de baja") + '</div>' + alta)


def movimientos(_):
    t = tabla([("Cuándo", 110, "l"), ("Qué pasó", 220, "l"), ("Detalle", None, "l"), ("Importe", 100, "r"), ("Quién", 80, "l"), ("Autorizó", 80, "l")], [["22/12 18:44", estado("Cajón abierto sin venta", "at"), "Con la tecla del cajón", "—", "Ana", "—"], ["22/12 16:10", "Ticket cancelado", "8 productos · «El cliente no lo lleva»", "$14.300", "Ana", "—"], ["22/12 13:02", "Descuento", "10 % a la venta 1.266", "$2.150", "Ana", "Carlos"], ["22/12 11:15", "Retiro", "Pago de un servicio · Luz", "$15.000", "Ana", "—"],
               ["21/12 19:20", estado("Cajón abierto sin venta", "at"), "Con la tecla del cajón", "—", "Lucía", "—"], ["21/12 17:48", "Devolución", "Venta 1.170 · «Se equivocó»", "$1.500", "Lucía", "Carlos"], ["21/12 12:31", "Renglón quitado", "Jamón cocido 0,300 kg", "$4.470", "Lucía", "—"], ["20/12 10:05", "Ticket cancelado", "3 productos · «Error de carga»", "$5.900", "Ana", "—"], ["19/12 18:02", "Descuento", "$500 a la venta 1.188", "$500", "Carlos", "—"], ["19/12 12:40", estado("Cajón abierto sin venta", "at"), "Con la tecla del cajón", "—", "Ana", "—"], ["18/12 17:15", "Ingreso", "Cambio", "$10.000", "Lucía", "—"], ["18/12 09:30", "Ticket cancelado", "1 producto · «Se arrepintió»", "$2.300", "Lucía", "—"]], None, 36, "Movimientos")
    us = tabla([("Usuario", None, "l"), ("Cajón", 70, "r"), ("Cancelados", 90, "r"), ("Descuentos", 90, "r")], [["Ana", estado("9", "at"), "6", "4"], ["Lucía", "3", "2", "1"], ["Carlos", "1", "0", "5"]], None, 36, "Por usuario")
    return G("Movimientos de caja", "Informes", "Informes", ti(4), f'<div style="flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 12px">{nums(num("13", "Veces que se abrió el cajón sin venta"), num("8", "Tickets cancelados", "$61.400", "info"), num("10", "Descuentos", "$18.700", "info"))}'
             + panel(fila(filtros(["Todo", "Cajón sin venta", "Cancelaciones", "Descuentos", "Devoluciones"], 0), SP, sel("", "Todos los usuarios", w=180), al="center") + t + nota("Vacío: «No hubo movimientos de este tipo en el período.»"), title="Qué pasó en la caja") + '</div>' + panel(us + nota("«Cajón» son las veces que se abrió sin venta. Sirve para comparar turnos: mirá el detalle antes de sacar conclusiones."), w=400, title="Por usuario"))


def auditoria(_):
    t = tabla([("Cuándo", 110, "l"), ("Qué se hizo", 250, "l"), ("Quién", 80, "l"), ("Autorizó", 90, "l"), ("Dónde", 90, "l"), ("Detalle", None, "l")], [["22/12 19:58", "Cierre de turno", "Ana", "—", "Caja", "Faltaron $2.000"], ["22/12 17:40", "Compra cargada", "Carlos", "—", "PC", "Distribuidora Sur · $237.097,20"], ["22/12 17:42", "Cambio de precios", "Carlos", "—", "PC", "2 productos desde una compra"], ["22/12 16:52", "Factura corregida y reenviada", "Carlos", "PIN", "PC", "Venta 1.281 · «Faltaba un dígito del DNI»"],
               ["22/12 13:02", "Descuento con autorización", "Ana", "Carlos (PIN)", "Caja", "10 % a la venta 1.266"], ["22/12 11:30", "Fiado sobre el límite", "Ana", "Carlos (PIN)", "Caja", "Jorge Ramírez · $6.200"], ["22/12 08:02", "Apertura de turno", "Ana", "—", "Caja", "Con $20.000"], ["21/12 20:31", "Copia de seguridad", "Sistema", "—", "PC", "Subida a Google Drive"], ["21/12 19:20", "Cajón abierto sin venta", "Lucía", "—", "Caja", "—"], ["21/12 10:14", "Límite de fiado cambiado", "Ana", "Carlos (PIN)", "Caja", "Marta Giménez · $40.000 → $60.000"], ["21/12 09:05", "Producto dado de baja", "Carlos", "—", "PC", "Galletitas Rex 150 g"], ["20/12 19:55", "Cierre de turno", "Lucía", "—", "Caja", "Sin diferencia"], ["20/12 16:20", "Devolución", "Lucía", "Carlos (PIN)", "Caja", "Venta 1.170 · $1.500"], ["20/12 11:48", "Cuenta de cobro conectada", "Carlos", "PIN", "PC", "Mercado Pago · Verdulería"], ["20/12 08:01", "Apertura de turno", "Lucía", "—", "Caja", "Con $20.000"], ["19/12 20:30", "Copia de seguridad", "Sistema", "—", "PC", "Subida a Google Drive"]], None, 36, "Auditoría")
    return G("Auditoría", "Informes", "Informes", ti(5, sel("", "Últimos 7 días", w=170) + btn("Descargar planilla", "sec", None, 34)), panel(fila(buscar("Buscar en el detalle"), sel("", "Todas las acciones", w=200), sel("", "Todos los usuarios", w=180), sel("", "Solo con PIN", w=150), al="center") + t + fila(btn("Ver más registros", "sec", None, 30), nota("Mostrando 16 de 214."), al="center")
             + nota("Este registro no se puede borrar ni cambiar. Vacío: «No hay registros con esos filtros.»"), title="Todo lo que se hizo"))


def precios(_):
    t = tabla([("Producto", None, "l"), ("Rubro", 130, "l"), ("Precio", 90, "r"), ("Sin cambiar hace", 150, "l"), (f"Costo desde entonces {NUEVO}", 230, "l"), ("", 170, "r")], [[n, r, p, estado(d, "err" if int(d.split()[0]) > 120 else "at"), c, btn("Cambiar el precio", "sec", None, 28) if n.startswith("Pilas") else ""] for n, r, p, d, c in (("Pilas Duracell AA ×2", "Almacén", "$2.400", "184 días", "Sin compras"), ("Shampoo Sedal 340 ml", "Almacén", "$3.100", "152 días", "Sin compras"), ("Atún La Campagnola", "Almacén", "$2.850", "131 días", "Subió 22 %"), ("Vino Trapiche Malbec", "Almacén", "$5.900", "118 días", "Subió 9 %"),
              ("Yerba Taragüí 500 g", "Almacén", "$2.700", "64 días", "Subió 12 %"), ("Mortadela Paladini", "Fiambrería", "$8.200", "61 días", "Subió 6 %"), ("Cebolla", "Verdulería", "$1.300", "47 días", "Igual"), ("Aceite Natura 900 ml", "Almacén", "$3.400", "44 días", "Subió 4 %"), ("Salame Milán Cagnoli", "Fiambrería", "$14.900", "41 días", "Subió 8 %"), ("Papa", "Verdulería", "$900", "38 días", "Igual"), ("Fideos Matarazzo 500 g", "Almacén", "$1.450", "36 días", "Subió 3 %"), ("Detergente Magistral 500 ml", "Almacén", "$2.900", "33 días", "Sin compras"), ("Arroz Gallo Oro 1 kg", "Almacén", "$2.300", "31 días", "Subió 5 %"))], 0, 40, "Precios sin cambiar")
    return G("Precios sin cambiar", "Informes", "Informes", ti(6, sel("", "Más de 30 días", w=170)), panel(aviso("at", "41 productos llevan más de 30 días con el mismo precio.", "En 12 subió el costo desde entonces.") + fila(buscar("Buscar un producto"), filtros(["Todos", "Donde subió el costo", "Sin compras"], 0), sel("", "Todos los rubros", w=180), al="center", gap=12) + t
             + nota("«Cambiar el precio» aparece en el renglón elegido y abre la ficha del producto. Vacío: «Todos los precios se cambiaron hace poco.»"), title="Precios que se quedaron viejos · 41"))


GRUPOS = [
    ("Hoy", [("Hoy", hoy), ("Hoy-bloque-sin-cargar", hoy_falla)]),
    ("Facturas", [("Facturas-pendientes", facturas), ("Corregir-y-reenviar", factura_corregir), ("Conflicto-de-numero", factura_conflicto), ("Facturas-todo-en-orden", facturas_vacio)]),
    ("Cobros recibidos y conciliación", [("Cobros-recibidos", cobros), ("Facturar-o-no-es-venta", cobro_facturar), ("Nota-de-credito-y-pausa", cobro_nc), ("Sin-conexion-MP", cobros_sin), ("Conciliacion", conciliacion)]),
    ("Informes", [("Ventas", ventas), ("Ventas-sin-datos", ventas_vacio), ("Ganancia", ganancia), ("Mapa-de-productos", mapa), ("Mermas", mermas), ("Movimientos-de-caja", movimientos), ("Auditoria", auditoria), ("Precios-sin-cambiar", precios)]),
]
