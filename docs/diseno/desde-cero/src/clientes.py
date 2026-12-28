"""Tanda 3f · Clientes y cuenta corriente."""
from gestion import *
from productos import APAG

TK = ["Clientes · 48", "Deudores · 9"]
Z_ = "Clientes"
CL = [("Marta Giménez", "11 5555-0142", "Debe $18.400 · al día", "info", ""), ("Jorge Ramírez", "11 5555-0177", "Debe $62.300 · pasó su límite", "err", ""), ("Susana Paz", "sin teléfono", "Debe $9.850 · vencido hace 12 días", "err", ""), ("Rubén Ortiz", "11 5555-0120", "Al día", "ok", ""),
      ("Claudia Benítez", "11 5555-0193", "A favor $2.000", "ok", ""), ("Héctor Luna", "11 5555-0108", "Debe $4.200 · vencido hace 41 días", "err", ""), ("Norma Díaz", "11 5555-0166", "Al día", "ok", ""), ("Panadería La Espiga", "11 5555-0151", "Debe $31.700 · al día", "info", ""), ("Oscar Molina", "11 5555-0139", "Al día", "ok", ""), ("Alicia Ferreyra", "11 5555-0184", "Debe $7.100 · al día", "info", "")]
MOV = [("22/12 11:42", "Compra · venta 1.284", "+$6.900", "$18.400", ""), ("20/12 18:05", "Pagó · efectivo", "−$10.000", "$11.500", "ok"), ("18/12 10:20", "Compra · venta 1.251", "+$8.300", "$21.500", ""), ("15/12 19:31", "Compra · venta 1.203", "+$4.700", "$13.200", ""),
       ("12/12 09:48", "Devolución · venta 1.170", "−$1.500", "$8.500", "info"), ("10/12 12:15", "Compra · venta 1.170", "+$10.000", "$10.000", ""), ("05/12 17:40", "Pagó · transferencia · facturado", "−$22.000", "$0", "ok"), ("01/12 10:02", "Compra · venta 1.064", "+$12.000", "$22.000", ""), ("28/11 18:12", "Compra · venta 1.031", "+$10.000", "$10.000", "")]


def tk(i, right=None):
    return tabs(TK, i, right if right is not None else btn("Cliente nuevo", "sec", "plus", 34))


def lista(sel_i=0, rows=None, f=0):
    rows = CL if rows is None else rows
    out = "".join(f'<a href="#" style="display: flex; align-items: center; gap: 10px; height: 50px; padding: 0 12px; text-decoration: none; color: {INK}; {ROW}; {"background: " + SEL + "; box-shadow: inset 4px 0 0 " + NAVY if i == sel_i else ""}"><span style="flex: 1; min-width: 0"><span style="display: block; font-weight: {700 if i == sel_i else 600}; {NW}">{n}</span><span style="display: block; font-size: 11.5px; color: {INK2}; {NW}">{t}</span></span>{estado(e, k)}</a>' for i, (n, t, e, k, _) in enumerate(rows))
    if not rows:
        out = vacio("user", "Todavía no cargaste clientes.", "Los clientes sirven para anotar el fiado y para facturar con sus datos.", btn("Cliente nuevo", "pri", "plus", 34))
    return (f'<section aria-label="Lista de clientes" style="flex: none; width: 430px; background: {SURF}; border: 1px solid {LINE}; border-radius: 8px; display: flex; flex-direction: column; overflow: hidden"><div style="flex: none; padding: 10px; border-bottom: 1px solid {LINE}; display: flex; flex-direction: column; gap: 8px">{fila(buscar("Buscar por nombre, teléfono o documento"))}{filtros(["Todos", "Con deuda", "De baja"], f)}</div>'
            f'<div style="flex: 1; min-height: 0; overflow: hidden; display: flex; flex-direction: column">{out}</div></section>')


def resumen():
    c = lambda n, t, d="", k="ok", a="": f'<div style="flex: 1; border: 1px solid {LINE}; border-radius: 8px; background: #fff; padding: 8px 14px; display: flex; align-items: center; gap: 10px"><div style="flex: 1"><div style="font-size: 12.5px; font-weight: 700; color: {INK2}">{t}</div><div style="display: flex; align-items: baseline; gap: 8px"><span style="font-size: 26px; font-weight: 900; letter-spacing: -0.02em">{n}</span>{estado(d, k) if d else ""}</div></div>{a}</div>'
    return f'<div style="flex: none; display: flex; gap: 12px">{c("$141.550", "Te deben en total", "9 clientes", "info")}{c("2", "Pasaron su límite", "", "err")}{c("3", "Para hacer hoy", "avisarles que están vencidos", "at", btn("Ver deudores", "sec", None, 30))}</div>'


def cuenta(baja=False, sin_turno=False, cajero=False):
    mv = tabla([("Fecha", 100, "l"), ("Movimiento", None, "l"), ("Importe", 90, "r"), ("Saldo", 90, "r")], [[f, estado(m, k) if k else m, f'<b style="color: {GREEN if i.startswith("−") else INK}">{i}</b>', s_] for f, m, i, s_, k in ([("10/12 18:40", "Pagó · efectivo", "−$10.000", "$0", "ok")] + MOV[5:] if baja else MOV)], None, 36, "Movimientos")
    tiles = (f'<div style="display: flex; gap: 10px"><div style="flex: 1.2; border: 2px solid {NAVY}; border-radius: 6px; padding: 7px 12px"><div style="font-size: 12px; font-weight: 700; color: {INK2}">Debe</div><div style="font-size: 32px; font-weight: 900; letter-spacing: -0.03em; line-height: 1.1">$18.400</div></div>'
             + "".join(f'<div style="flex: 1; border: 1px solid {LINE}; border-radius: 6px; padding: 8px 12px"><div style="font-size: 12px; font-weight: 700; color: {INK2}">{t}</div><div style="font-size: 20px; font-weight: 800">{v}</div><div style="font-size: 12px; color: {INK2}">{d}</div></div>' for t, v, d in (("Límite de fiado", "$40.000", "le quedan $21.600"), ("Lo más viejo", "12 días", "plazo de 30 días"), ("Último pago", "$10.000", "el 20/12")))
             + '</div>')
    av = (aviso("apag", "Cliente dado de baja el 10/12.", "No se le puede fiar. Sus movimientos se conservan.", "Reactivar") if baja else aviso("at", "Abrí el turno para cobrar.", "Con la caja cerrada no se puede cobrar una deuda.", "Ir a la caja") if sin_turno else "")
    datos = sec("Datos") + kv([("Teléfono", "11 5555-0142"), ("Documento", "DNI 14.552.871"), ("Plazo para pagar", "30 días (el general)"), ("Cliente desde", "03/2025")])
    acc = (btn("WhatsApp", "sec", None, 32) + btn("Editar", "sec", None, 32) + btn("Cobrar", "pri", "cash", 32, APAG if (sin_turno or baja) else "")) if not baja else btn("Reactivar", "pri", None, 32)
    pie_baja = "" if (cajero or baja) else SP + f'<div style="display: flex; justify-content: flex-end; border-top: 1px solid {LINE}; padding-top: 8px">{btn("Dar de baja el cliente", "danger", None, 32)}</div>'
    if baja:
        tiles = tiles.replace("$18.400", "$0").replace("le quedan $21.600", "no se le puede fiar").replace("12 días", "—").replace("el 20/12", "el 10/12")
    return panel(av + tiles + f'<div style="flex: 1; min-height: 0; display: flex; gap: 14px"><div style="flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 8px">{sec("Movimientos", f"<span style=&quot;font-weight: 500&quot;>los últimos de 64</span>")}{mv}{fila(btn("Ver más movimientos", "sec", None, 30))}</div>'
                 f'<div style="flex: none; width: 300px; display: flex; flex-direction: column; gap: 8px">{datos}{pie_baja}</div></div>', title="Marta Giménez", right=acc)


def clientes(_): return G("Lista y cuenta", Z_, "Clientes", tk(0), f'<div style="flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 12px">{resumen()}<div style="flex: 1; min-height: 0; display: flex; gap: 12px">{lista()}{cuenta()}</div></div>')
def sin_turno(_): return G("Sin turno abierto", Z_, "Clientes", tk(0), f'<div style="flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 12px"><div style="flex: 1; min-height: 0; display: flex; gap: 12px">{lista()}{cuenta(sin_turno=True, cajero=True)}</div></div>', quien="Ana · Cajero")
def baja(_): return G("Cliente dado de baja", Z_, "Clientes", tk(0), f'<div style="flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 12px">{resumen()}<div style="flex: 1; min-height: 0; display: flex; gap: 12px">{lista(0, [("Marta Giménez", "11 5555-0142", "De baja desde el 10/12", "off", ""), ("Tomás Aguirre", "11 5555-0111", "De baja desde el 02/09", "off", ""), ("Almacén Los Pinos", "sin teléfono", "De baja desde el 14/06", "off", "")], f=2)}{cuenta(baja=True)}</div></div>')


def vacios(_):
    return G("Vacío y fiado apagado", Z_, "Clientes", tabs(["Clientes · 0", "Deudores · 0"], 0, btn("Cliente nuevo", "sec", "plus", 34)), f'<div style="flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 12px">{aviso("apag", "El fiado está apagado.", "Los clientes se pueden cargar igual, para facturarles. Para fiar, prendelo en Configuración.", "Ir a Configuración")}<div style="flex: 1; min-height: 0; display: flex; gap: 12px">{lista(-1, [])}{panel(vacio("user", "Elegí un cliente de la lista", "Acá vas a ver cuánto debe, sus movimientos y el botón para cobrarle."))}</div></div>')


def ficha_m(cajero=False):
    return modal("Editar cliente" if cajero else "Cliente nuevo", fila(field("Nombre", "Marta Giménez", fid="kn")) + fila(field("Teléfono (WhatsApp)", "11 5555-0142", fid="kt"), sel("Documento", "DNI", w=110), field("Número", "14.552.871", fid="kd"))
                 + fila(field("Límite de fiado", "60.000" if cajero else "40.000", suffix="$", fid="kl"), field("Plazo para pagar", "", suffix="días", fid="kp"), field("Ya debía (saldo inicial)", "0", suffix="$", fid="ks"))
                 + nota("Plazo vacío: usa el general (30 días). El saldo inicial se carga una sola vez, al crear el cliente.") + (pin_row("Cambiar el límite de fiado pide el PIN del Dueño.") if cajero else ""), SP + btn("Volver", "sec") + btn("Guardar", "pri", "check"), 600, "Ana · Cajero" if cajero else "")


def alta(_):
    m2 = modal("No se puede dar de baja", aviso("err", "Marta Giménez debe $18.400.", "Cobrale o ajustá la cuenta antes de darla de baja.") + nota("Con saldo a favor tampoco: primero hay que devolvérselo."), SP + btn("Volver", "pri"), 420)
    return G("Alta, edición y baja", Z_, "Clientes", tk(0), f'<div style="flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 12px">{resumen()}<div style="flex: 1; min-height: 0; display: flex; gap: 12px">{lista()}{cuenta()}</div></div>', ficha_m(True) + m2)


def cobrar_m(digital=False):
    imp = tabla([("Compra", None, "l"), ("Debía", 66, "r"), ("Se paga", 66, "r"), ("Queda", 60, "r")], [["28/11 · venta 1.031", "$1.500", "$1.500", "$0"], ["15/12 · venta 1.203", "$4.700", "$4.700", "$0"], ["18/12 · venta 1.251", "$8.300", "$3.800", "$4.500"], ["22/12 · venta 1.284", "$6.900", "—", "$6.900"]], None, 34, "Qué se paga")
    izq = (fila(field("Cuánto paga", "10.000", suffix="$", fid="wq"), btn("Todo: $18.400", "sec", None, 34)) + f'<div><div style="font-size: 12px; font-weight: 600; color: {INK2}; margin-bottom: 3px">Con qué paga</div>{seg(["Efectivo", "Transferencia", "QR", "Tarjeta"], 1 if digital else 0, True)}</div>'
           + (fila(sel("Cuenta que recibe", "Mercado Pago · Local · CUIT 27-18456789-3")) + aviso("ok", "Se factura sola:", "Factura C por $10.000 a nombre de Marta Giménez (DNI 14.552.871).") if digital else
              fila(field("Recibió", "10.000", suffix="$", fid="wr"), f'<div style="flex: 1; height: 34px; display: flex; align-items: center; font-weight: 700">Vuelto $0</div>') + aviso("info", "Sin factura.", "El efectivo no se factura salvo que lo pida.") + check("Hacer factura por este pago")))
    der = (sec("Qué se paga, de lo más viejo a lo más nuevo") + imp + kv([("Debe ahora", "$18.400"), ("Paga", "−$10.000"), ("Va a deber", "$8.400")], True))
    return modal("Cobrar a Marta Giménez", f'<div style="display: flex; gap: 16px"><div style="flex: 1.2; min-width: 0; display: flex; flex-direction: column; gap: 10px">{izq}</div><div style="flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 8px">{der}</div></div>'
                 + nota("Si paga de más, lo que sobra queda a favor. Un cobro repetido por error no se duplica: «Este cobro ya estaba registrado.»"), check("Imprimir el comprobante", True) + SP + btn("Volver", "sec") + btn("Esperar transferencia" if digital else "Cobrar $10.000", "pri", "check", 40), 960, "Cobro de cuenta")


def base():
    """Vista del cajero: sin el total que le deben al local ni la baja."""
    return f'<div style="flex: 1; min-height: 0; min-width: 0; display: flex; gap: 12px">{lista()}{cuenta(cajero=True)}</div>'


def cobrar(_): return G("Cobrar una deuda en efectivo", Z_, "Clientes", tk(0), base(), cobrar_m(), quien="Ana · Cajero")
def cobrar_dig(_): return G("Cobrar una deuda con transferencia", Z_, "Clientes", tk(0), base(), cobrar_m(True), quien="Ana · Cajero")


def cobrado(_):
    m = modal("Cobro registrado", f'<div style="display: flex; flex-direction: column; align-items: center; gap: 6px; text-align: center; padding: 6px 0"><span style="color: {GREEN}">{icon("check", 36, sw=2.2)}</span><b style="font-size: 20px">Marta Giménez pagó $10.000</b><span style="font-size: 13.5px; color: {INK2}">Ahora debe $8.400</span></div>'
              + aviso("ok", "Factura C 0003-00001912 por $10.000.", "Con CAE. Se imprimió con el comprobante.") + nota("Si ARCA tarda: «Comprobante en trámite. Sale solo cuando ARCA responda.» Con transferencia, QR o tarjeta la espera es la misma del cobro de una venta."),
              btn("Reimprimir", "sec", "printer") + btn("Enviar el saldo por WhatsApp", "sec") + SP + btn("Listo", "pri"), 520)
    return G("Cobro registrado", Z_, "Clientes", tk(0), base(), m, quien="Ana · Cajero")


DE = [("Jorge Ramírez", "$62.300", "$20.300", "$30.000", "$12.000", "Pasó su límite · vencido", "err", True), ("Panadería La Espiga", "$31.700", "$31.700", "—", "—", "Al día", "ok", True), ("Marta Giménez", "$18.400", "$18.400", "—", "—", "Al día", "ok", True), ("Susana Paz", "$9.850", "—", "$9.850", "—", "Vencido hace 12 días", "err", False),
      ("Alicia Ferreyra", "$7.100", "$7.100", "—", "—", "Al día", "ok", True), ("Héctor Luna", "$4.200", "—", "—", "$4.200", "Vencido hace 41 días", "err", True), ("Raúl Sosa", "$3.900", "$3.900", "—", "—", "Al día", "ok", True), ("Mirta Acosta", "$2.600", "$2.600", "—", "—", "Al día", "ok", True), ("Kiosco Don Luis", "$1.500", "$1.500", "—", "—", "Al día", "ok", True)]


def deudores_c():
    t = tabla([("", 22, "l"), ("Cliente", None, "l"), ("Debe", 90, "r"), ("Hasta 30 días", 100, "r"), ("31 a 60", 90, "r"), ("Más de 60", 90, "r"), ("", 220, "l"), ("", 150, "r")],
              [[cb(k == "err" and tel), n, f"<b>{d}</b>", a, b, c, estado(e, k), (btn("Enviar el saldo", "sec", None, 28) if n == "Jorge Ramírez" else "") if tel else estado("Sin teléfono", "off")] for n, d, a, b, c, e, k, tel in DE], 0, 40, "Deudores")
    tot = f'<div style="display: flex; gap: 10px; height: 36px; align-items: center; padding: 0 12px; border: 1px solid {LINE}; border-radius: 6px; font-weight: 800"><span style="width: 22px"></span><span style="flex: 1">Total · 9 clientes</span><span style="width: 90px; text-align: right">$141.550</span><span style="width: 100px; text-align: right">$85.500</span><span style="width: 90px; text-align: right">$39.850</span><span style="width: 90px; text-align: right">$16.200</span><span style="width: 220px"></span><span style="width: 150px"></span></div>'
    return panel(fila(buscar("Buscar un cliente"), filtros(["Todos", "Vencidos", "Pasaron el límite"], 0), al="center", gap=12) + t + tot + nota("«Enviar el saldo» aparece en el renglón elegido. 1 cliente no tiene teléfono cargado. Enter abre la cuenta del cliente. Sin deudas: «Nadie te debe nada.»"),
                 title="Quién te debe y hace cuánto", right=f'<span style="font-size: 12.5px; color: {INK2}">2 marcados</span>' + btn("Enviar el saldo a los marcados", "pri", None, 32))


def deudores(_): return G("Deudores", Z_, "Clientes", tk(1, btn("Imprimir la lista", "sec", "printer", 34)), deudores_c())
def whatsapp(_):
    txt = "Hola Jorge, te escribimos de El Molino.<br>Tu cuenta tiene un saldo de <b>$62.300</b>, y <b>$41.800 están vencidos</b>.<br>Lo más viejo es del 10/10.<br>Cuando puedas, pasá a ponerte al día. ¡Gracias!"
    m = modal("Enviar el saldo por WhatsApp", f'<span style="font-size: 14px">A <b>Jorge Ramírez</b> · 11 5555-0177 · 1 de 2</span><div style="border: 1px solid {BORDE}; border-radius: 6px; padding: 10px 12px; font-size: 13.5px; line-height: 1.55">{txt}</div>'
              + aviso("off", "Sin internet no se abre WhatsApp Web.", "Copiar el texto anda igual.") + nota("El sistema no manda nada solo: se abre WhatsApp con el texto listo y vos lo enviás. Con varios marcados, va de a uno."),
              btn("Saltear", "sec") + SP + btn("Copiar el texto", "sec") + btn("Abrir WhatsApp", "pri"), 520)
    return G("Enviar el saldo", Z_, "Clientes", tk(1, btn("Imprimir la lista", "sec", "printer", 34)), deudores_c(), m)


GRUPOS = [
    ("Clientes y su cuenta", [("Clientes", clientes), ("Alta-edicion-y-baja", alta), ("Cliente-de-baja", baja), ("Vacio-y-fiado-apagado", vacios)]),
    ("Cobrar una deuda", [("Sin-turno", sin_turno), ("Cobrar-efectivo", cobrar), ("Cobrar-transferencia", cobrar_dig), ("Cobro-registrado", cobrado)]),
    ("Deudores", [("Deudores", deudores), ("Enviar-saldo", whatsapp)]),
]
