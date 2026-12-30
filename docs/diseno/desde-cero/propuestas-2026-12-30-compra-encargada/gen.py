"""Compra encargada en la PC (T-AND2-03, RF-78, RF-94, RN-27, RF-18), a 1920 como las láminas de base.

Aprobadas por delegación del Dueño el 2026-12-30. Parte de H-Usuarios-y-PIN-1920 (con la lista de propuestas-2026-12-30-encargado), Q-Pedido-borrador-1920,
Q-Pedido-enviado-1920, Q-Boleta-revisar-1920 (la foto) y Q-Reposicion-1920.

Uso: python3 -B gen.py   (escribe project/*.dc.html)
Usa las piezas del lienzo (../src) sin tocarlas. Ver: make lienzo LIENZO=<esta carpeta> SALIDA=<carpeta temporal> PANTALLAS="…".
"""
import importlib.util, os, sys
AQUI = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.join(AQUI, "..", "src"))
from gestion import *  # noqa: E402  piezas del lienzo
from caja import anot  # noqa: E402
from compras import tc, boleta_img, cargar_c, Z_  # noqa: E402
from config import sw  # noqa: E402

_spec = importlib.util.spec_from_file_location("encargado", os.path.join(AQUI, "..", "propuestas-2026-12-30-encargado", "gen.py"))
enc = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(enc)  # la lista de usuarios con encargado y vista simple, tal cual

GRIS = "#5B6573"
PROV = "Maxiconsumo"


def motivo(t):
    """Por qué está en la lista. Mismo dibujo que estado(): ícono y palabra, nunca solo color."""
    if not t:
        return f'<span style="color: {INK2}">—</span>'
    c, ic = {"Se acabó": (RED, "x"), "Queda poco": (AMB, "alert"), "Se vende": (GRIS, "check")}[t]
    return f'<span style="display: inline-flex; align-items: center; gap: 4px; color: {c}; font-weight: 600; font-size: 12.5px; white-space: nowrap">{icon(ic, 13)}{t}</span>'


def suave(t):
    return f'<span style="color: {INK2}">{t}</span>'


# ---------- Configuración › Usuarios: el permiso
def usuarios(w):
    puede = tabla([("", None, "l"), ("Cajero", 84, "l"), ("Dueño", 56, "l")],
                  [[a, estado("Sí", "ok") if c == 1 else (estado("Con PIN", "info") if c == 2 else estado("No", "off")), estado("Sí", "ok")]
                   for a, c in (("Vender y cobrar", 1), ("Abrir y cerrar el turno", 1), ("Cargar productos", 1), ("Ver clientes y cobros", 1), ("Fiar sobre el límite", 2), ("Compras y ofertas", 0), ("Ver costos y ganancia", 0), ("Configuración", 0))], None, 32, "Lo que no cambia")
    perm = (sw("Hacer descuentos", True, "Sin pedirte el PIN.") + sw("Abrir el cajón sin venta", True, "Queda anotado cada vez.") + sw("Hacer devoluciones", False, "Apagado: cada devolución pide tu PIN.")
            + aviso("info", "Aun con permiso, la devolución pide tu PIN", "si anula la venta entera o si lo devuelto pasa la mitad del total. Devolver una seña o un envase lo pide siempre.")
            + sw("Hacer las compras", True, "Ve en el celular los pedidos que le mandás.")
            + fila(SP, btn("Guardar los permisos de Ana", "pri", "check", 34), al="center"))
    n = anot("La columna de la derecha es la de H-Usuarios-y-PIN-1920 con una llave más, la cuarta: el permiso «Hace las compras» de RF-94, apagado por defecto y solo para un cajero. "
             "Apagada dice «No ve pedidos en el celular.» Se puede apagar con una compra sin terminar: desde ahí, lo que responda se rechaza con el motivo. "
             "Guardar pide el PIN del Dueño, como las otras tres.")
    der = enc.col(panel(perm, title="Permisos de Ana", flex="none"), panel(puede + nota("«Con PIN»: lo hace el cajero si ponés tu PIN en el momento."), title="Igual para todos los cajeros"), w=400)
    # La columna de los botones, 28 px más ancha que en la lista de base: ahí «Cambiar el PIN» de Lucía quedaba cortado.
    return enc.marco(w, "Usuarios y PIN · permiso Hace las compras", enc.col(enc.lista(1, extra=n)) + der).replace("width: 252px", "width: 280px")


# ---------- Pedidos
#        producto, motivo, bultos, son, último costo, estimado, viene en
ITEMS = [("Aceite Natura 900 ml", "Se acabó", 2, "24 u.", "$2.410,00", "$57.840,00", "bultos"),
         ("Yerba Playadito 1 kg", "Queda poco", 3, "30 u.", "$3.620,00", "$108.600,00", "bultos"),
         ("Fideos Matarazzo 500 g", "Se vende", 1, "24 u.", "$890,00", "$21.360,00", "bulto"),
         ("Coca-Cola 2,25 L", "Se acabó", 2, "16 u.", "$2.480,00", "$39.680,00", "packs"),
         ("Azúcar Ledesma 1 kg", "", 1, "10 u.", "$1.150,00", "$11.500,00", "bulto")]
TOTAL = "$238.980,00"


def pedidos_izq(estado_sel, k="info"):
    ps = [(PROV, estado_sel, k, TOTAL), ("Frigorífico Paladini", "Enviado el 20/12 · llega el 23/12", "info", "$205.000,00"), ("La Serenísima", "Recibido el 20/12", "ok", "$96.450,00"), ("Arcor Distribución", "Anulado el 10/12", "off", "$73.200,00")]
    l = "".join(f'<a href="#" style="display: flex; align-items: center; gap: 10px; height: 52px; padding: 0 12px; text-decoration: none; color: {INK}; {ROW}; {"background: " + SEL + "; box-shadow: inset 4px 0 0 " + NAVY if i == 0 else ""}"><span style="flex: 1; min-width: 0"><span style="display: block; font-weight: {700 if i == 0 else 600}; {NW}">{n}</span>{estado(e, kk)}</span><b>{t}</b></a>' for i, (n, e, kk, t) in enumerate(ps))
    return f'<section aria-label="Pedidos" style="flex: none; width: 330px; background: {SURF}; border: 1px solid {LINE}; border-radius: 8px; display: flex; flex-direction: column; overflow: hidden"><div style="flex: none; padding: 10px; border-bottom: 1px solid {LINE}">{filtros(["Todos", "Borradores", "Enviados", "Recibidos"], 0)}</div>{l}</section>'


def borrador_c(nota_extra=""):
    mas_menos = lambda c: f'<span style="display: inline-flex; align-items: center; gap: 4px">{ibtn("Menos", "minus")}<b style="width: 22px; text-align: center">{c}</b>{ibtn("Más", "plus")}</span>'
    t = tabla([("Producto", None, "l"), ("Motivo", 92, "l"), ("Cantidad", 100, "l"), ("Son", 44, "r"), ("Último costo", 80, "r"), ("Estimado", 98, "r"), ("", 30, "r")],
              [[n, motivo(m), mas_menos(c), u, co, im, ibtn("Quitar", "x")] for n, m, c, u, co, im, _ in ITEMS], 0, 42, "Pedido")
    msg = "Hola, te paso el pedido de El Molino:<br>• 2 bultos Aceite Natura 900 ml<br>• 3 bultos Yerba Playadito 1 kg<br>• 1 bulto Fideos Matarazzo 500 g<br>• 2 packs Coca-Cola 2,25 L<br>• 1 bulto Azúcar Ledesma 1 kg<br>Gracias."
    return (pedidos_izq("Borrador · hoy")
            + panel(fila(buscar("Escaneá o buscá un producto para sumarlo"), al="center") + t + kv([("9 bultos · total estimado", TOTAL)], True) + nota_extra,
                    title=f"{PROV} · borrador", right=btn("Descartar", "danger", None, 32) + btn("Mandar al celular…", "sec", None, 32))
            + panel(f'<div style="border: 1px solid {LINE}; background: {BG}; border-radius: 6px; padding: 10px 12px; font-size: 13.5px; line-height: 1.55">{msg}</div>' + check("Incluir el último costo", False, "sin marcar, el pedido no lleva precios") + SP
                    + fila(btn("Copiar el texto", "sec", None, 36, "flex: 1; justify-content: center")) + fila(btn("Mandar por WhatsApp", "pri", None, 40, "flex: 1; justify-content: center")), w=300, title="Así le llega"))


def borrador(_):
    n = anot("El motivo sale de la lista de reposición y se guarda con el renglón: «Se acabó», «Queda poco» o «Se vende». Un producto sumado a mano que no está anotado va con raya. "
             "«Mandar al celular…» abre «Mandar la compra»; el botón principal sigue siendo «Mandar por WhatsApp». El resto es la lámina aprobada.")
    return G("Pedido en borrador con motivo", Z_, "Compras", tc(2, btn("Pedido nuevo", "sec", "plus", 34)), borrador_c(n))


def lab(t):
    return f'<div style="font-size: 12px; font-weight: 600; color: {INK2}; margin-bottom: 3px">{t}</div>'


def mandar_m(sin_nadie=False):
    quien = lab("¿Quién va a comprar?") + (seg(["Voy yo"], 0) if sin_nadie else seg(["Ana", "Lucía", "Voy yo"], 0))
    aviso_nadie = aviso("info", "Nadie más puede hacer las compras.", "Se da el permiso en Configuración › Usuarios y PIN.", "Ir a Usuarios") if sin_nadie else ""
    plata = fila(field("Que no gaste más de", "250.000,00", suffix="$", fid="mt"), field("Efectivo que le das" if not sin_nadie else "Efectivo que llevás", "250.000,00" if not sin_nadie else "0,00", suffix="$", fid="me"), field("Consultarte desde", "10", suffix="% de aumento", fid="mc"))
    cuerpo = (f'<div>{quien}</div>' + aviso_nadie + plata
              + sw("Que vea el último costo", True, "Nunca ve precios de venta ni ganancias.")
              + nota("El efectivo no sale de la caja: el retiro se anota aparte.")
              + (anot("Sin nadie con el permiso queda solo «Voy yo», ya elegido, y el aviso. Con «Voy yo» el campo dice «Efectivo que llevás» y el botón, «Mandar a mi celular»; lo demás no cambia.") if sin_nadie else
                 anot("Vienen puestos los valores de la última vez. No pide PIN; queda registrado. Efectivo en 0 es válido. Errores: «Poné un tope mayor que cero.» · «El porcentaje va de 1 a 100.» "
                      "Si falla: «No se pudo mandar. Probá de nuevo.» Después de mandar el pedido no se edita: se anula y se arma otro.")))
    return modal("Mandar la compra", cuerpo, f'<span style="font-size: 12.5px; color: {INK2}">{PROV} · 5 productos · {TOTAL}</span>' + SP + btn("Volver", "sec") + btn("Mandar a mi celular" if sin_nadie else "Mandar a Ana", "pri", "check"), 560)


def mandar(_): return G("Mandar la compra", Z_, "Compras", tc(2, btn("Pedido nuevo", "sec", "plus", 34)), borrador_c(), mandar_m())
def mandar_nadie(_): return G("Mandar la compra sin nadie con el permiso", Z_, "Compras", tc(2, btn("Pedido nuevo", "sec", "plus", 34)), borrador_c(), mandar_m(True))


def pediste(c, v):
    return f"{c} {v}"


def en_celular(_):
    resp = [(estado("Lo llevó", "ok"), "$29.500,00"), (estado("Llevó menos: 2", "at"), "$36.200,00"), (estado("No había", "off"), suave("—")), (suave("Sin responder"), ""), (suave("Sin responder"), "")]
    t = tabla([("Producto", None, "l"), ("Motivo", 92, "l"), ("Pediste", 64, "l"), ("Respondió", 116, "l"), ("Precio de hoy", 90, "r")],
              [[n, motivo(m), pediste(c, v), r, p] for (n, m, c, u, co, im, v), (r, p) in zip(ITEMS, resp)], None, 40, "Pedido")
    izq = panel(aviso("info", "Lo tiene Ana en el celular desde hoy 09:15.", "Respondió 3 de 5.") + t
                + anot("Se actualiza sola cuando el celular de Ana sube respuestas; sin conexión de su lado queda lo último que subió. "
                       "Los botones del pedido enviado no cambian. Un pedido mandado al celular no se edita."),
                title=f"{PROV} · pedido de hoy", right=btn("Anular", "danger", None, 32) + btn("Marcar recibido", "sec", None, 32) + btn("Llegó: cargar la compra", "pri", "check", 32))
    der = panel(kv([("Quién compra", "Ana"), ("Tope", "$250.000,00"), ("Efectivo que le diste", "$250.000,00"), ("Consulta desde", "10 %"), ("Ve el último costo", "Sí"), ("Última respuesta", "Hoy 10:24"), ("Lleva", "$131.400,00")], True), w=300, title="La compra")
    return G("Pedido en el celular de quien compra", Z_, "Compras", tc(2, btn("Pedido nuevo", "sec", "plus", 34)), pedidos_izq("En el celular · 3 de 5") + izq + der)


def terminada(_):
    #        respondió, precio de hoy (bulto), último (bulto), cambio
    resp = [(estado("Lo llevó", "ok"), "$29.500,00", "$28.920,00", "Subió 2 %", ""),
            (estado("Llevó menos: 2", "at"), "$36.200,00", "$36.200,00", "Igual", ""),
            (estado("No había", "off"), suave("—"), "$21.360,00", "", ""),
            (estado("Estaba caro", "at"), "$23.808,00", "$19.840,00", estado("Subió 20 %", "at"), ""),
            (estado("Llevó otro", "info"), "$11.200,00", suave("—"), "", "Llevó Azúcar Chango 1 kg")]
    prod = lambda n, otro: f'<span style="display: block; line-height: 1.25; {NW}">{n}</span><span style="display: block; font-size: 12.5px; line-height: 1.25; color: {INK2}; {NW}">{otro}</span>' if otro else n
    t = tabla([("Producto", None, "l"), ("Pediste", 64, "l"), ("Respondió", 116, "l"), ("Precio de hoy", 86, "r"), ("Último costo", 86, "r"), ("", 100, "l")],
              [[prod(n, o), pediste(c, v), r, p, ul, ca] for (n, m, c, u, co, im, v), (r, p, ul, ca, o) in zip(ITEMS, resp)], None, 44, "Lo que respondió")
    izq = panel(aviso("ok", "Ana terminó la compra hoy 11:40.", "Falta leer la boleta para cargar los costos.") + t
                + nota("Los precios son por bulto. Los costos cambian recién cuando guardás la compra.")
                + anot("No lleva la columna del motivo: acá importa lo respondido. «Leer la boleta» abre «Leer una boleta con IA» (Q-Boleta-subir-1920) con la hoja elegida, el proveedor y este pedido ya puestos; ahí se manda. Con varias hojas se lee de a una: cada una es una lectura y una compra del mismo pedido. "
                       "«Llegó: cargar la compra» la carga a mano con lo respondido ya puesto. Sin fotos: «Ana no sacó la foto de la boleta.» y «Leer la boleta» apagado."),
                title=f"{PROV} · pedido de hoy", right=btn("Marcar recibido", "sec", None, 32) + btn("Llegó: cargar la compra", "sec", None, 32))
    fotos = f'<div style="display: flex; gap: 8px">{"".join(f"""<div style="flex: 1; min-width: 0">{boleta_img(170, f"boleta-{i}.jpg")}</div>""" for i in (1, 2))}</div>'
    der = panel(kv([("Gastó", "$142.600,00"), ("Le diste", "$250.000,00"), ("Te devuelve", "$107.400,00")], True)
                + nota("No mueve la caja.")
                + sec("Boleta · 2 fotos") + fotos + fila(btn("Ver grande", "sec", None, 40), btn("Leer la hoja 1", "pri", "image", 40, "flex: 1; justify-content: center"))
                + anot("Gastó más que el efectivo: la última fila dice «Puso de su plata» y el importe. Efectivo en 0: solo «Gastó». Con varias hojas, tocar una la elige (borde azul); «Ver grande» abre la elegida. El botón dice «Leer la hoja 1»."),
                w=300, title="Rendición de Ana")
    return G("Compra terminada", Z_, "Compras", tc(2, btn("Pedido nuevo", "sec", "plus", 34)), pedidos_izq("Terminada · falta la boleta", "at") + izq + der)


# ---------- Reposición con «Queda poco»
#     producto, vendido, quedan, viene en, sugerido, marcado, mínimo, motivo, quién
RE = [("Aceite Natura 900 ml", "21 u.", "0 u.", "Bulto de 12", "2 bultos", True, "6", "Se acabó", "Ana · hoy"),
      ("Yerba Playadito 1 kg", "23 u.", "4 u.", "Bulto de 10", "3 bultos", True, "6", "Queda poco", "Lucía · hoy"),
      ("Coca-Cola 2,25 L", "38 u.", "2 u.", "Pack de 8", "2 packs", True, "", "Se acabó", "Ana · ayer"),
      ("Fideos Matarazzo 500 g", "19 u.", "15 u.", "Bulto de 24", "1 bulto", True, "", "", ""),
      ("Arroz Gallo Oro 1 kg", "12 u.", "9 u.", "Bulto de 10", "1 bulto", False, "", "Queda poco", "Carlos · 28/12"),
      ("Lavandina Ayudín 1 L", "8 u.", "11 u.", "Bulto de 12", "—", False, "", "", "")]


def reposicion(_):
    pl = tabla([("Proveedor", None, "l"), ("Para pedir", 80, "r")], [[f'{PROV}<span style="display: block; font-size: 12.5px; font-weight: 400; color: {INK2}">4 anotados</span>', "<b>6</b>"], ["Frigorífico Paladini", "4"], ["La Serenísima", "5"], ["Distribuidora Sur", "3"], [estado("Sin proveedor", "at"), "2"]], 0, 44, "Proveedores")
    hallado = (f'<div role="listbox" aria-label="Resultados" style="border: 1px solid {LINE}; border-radius: 6px; background: {SURF}"><div role="option" aria-selected="true" style="display: flex; align-items: center; gap: 10px; height: 44px; padding: 0 12px; background: {SEL}; box-shadow: inset 4px 0 0 {NAVY}; border-radius: 6px">'
               f'<b style="{NW}">Yerba Amanda 1 kg</b>{suave("7790387000211 · quedan 3 u.")}{SP}{btn("Queda poco", "sec", "alert", 30)}{btn("Se acabó", "sec", "x", 30)}</div></div>')
    anotado = lambda m, q: f'<span style="display: flex; align-items: center; gap: 8px">{motivo(m)}{suave(q)}{btn("Quitar", "sec", None, 26)}</span>' if m else ""
    t = tabla([("", 22, "l"), ("Producto", None, "l"), ("Vendido en 9 días", 130, "r"), ("Quedan", 75, "r"), ("Mínimo", 70, "r"), ("Viene en", 90, "l"), ("Sugerido", 80, "r"), ("Pedir", 110, "l")],
              [[cb(o), f"{n}{anotado(m, q)}", v, estado(qd, "err") if mi and int(qd.split()[0]) <= int(mi) else qd, f"{mi} u." if mi else suave("—"), p, f"<b>{s_}</b>", f'<span style="display: inline-flex; align-items: center; gap: 4px">{ibtn("Menos", "minus")}<b style="width: 22px; text-align: center">{s_.split()[0] if o else 0}</b>{ibtn("Más", "plus")}</span>'] for n, v, qd, p, s_, o, mi, m, q in RE], 0, 48, "Reposición")
    der = panel(t + anot("«Queda poco» se anota donde hoy se anota «Se acabó»: en «Anotar un producto que falta», eligiendo cuál de los dos. El renglón dice cuál es, quién y cuándo; «Quitar» lo saca, como hoy. "
                         "Anotar el otro sobre uno ya anotado lo cambia. La lista mira por defecto desde la última compra a ese proveedor; el desplegable deja además los días de siempre. Lo demás es la lámina aprobada."),
                title=f"{PROV} · 6 productos para pedir", right=f'<span style="font-size: 12.5px; color: {INK2}">4 marcados · $227.480,00 estimado</span>' + btn("Sugerencias de la IA", "sec", None, 32) + btn("Armar el pedido", "pri", "check", 32))
    arriba = f'<div style="flex: none; display: flex; flex-direction: column; gap: 6px">{fila(buscar("Anotar un producto que falta", "yerba ama", True), al="center")}{hallado}</div>'
    cuerpo = arriba + f'<div style="flex: 1; min-height: 0; display: flex; gap: 12px">{panel(pl, w=340, title="Por proveedor")}{der}</div>'
    return G("Reposición con Queda poco", Z_, "Compras", tc(1, sel("", "Desde la última compra · 9 días", w=290)), cuerpo, col=True)


def diferencias(_):
    """Cargar la compra de la boleta: qué no coincide con lo que respondió quien compró (RF-78)."""
    dif = lambda n, t: f'<li style="padding: 2px 0"><b>{n}:</b> {t}</li>'
    caja = (f'<div style="flex: none; border: 1px solid #E3C98A; background: #FDF6E3; border-radius: 6px; padding: 8px 12px; font-size: 13.5px"><span style="display: flex; align-items: center; gap: 8px; color: {AMB}; font-weight: 700">{icon("alert", 16)}<span style="color: {INK}">3 diferencias con lo que anotó Ana</span></span>'
            f'<ul style="margin: 4px 0 0; padding: 0 0 0 24px; list-style: none">{dif("Fanta 1,5 L", "anotó 24 u. y la boleta dice 12 u.")}{dif("Sprite 500 ml", "anotó $1.150,00 cada uno y la boleta dice $1.210,00.")}{dif("Azúcar Chango 1 kg", "lo llevó y no está en esta boleta.")}</ul></div>')
    cuerpo = cargar_c()
    marca = '<div style="display: flex; gap'
    i = cuerpo.index(marca)
    n = anot("El aviso va arriba de los datos de la compra, antes de guardar, solo si el pedido elegido se mandó al celular. Sin diferencias: «Coincide con lo que anotó Ana.» en verde. Se recalcula al corregir un renglón. No traba guardar.")
    return G("Boleta contra lo respondido", Z_, "Compras", tc(0, btn("Volver a la lista", "sec", None, 34)), cuerpo[:i] + caja + n + cuerpo[i:])


LAMINAS = [("Q-Boleta-contra-lo-respondido", diferencias), ("H-Usuarios-hace-las-compras", usuarios), ("Q-Pedido-borrador-motivo", borrador), ("Q-Mandar-la-compra", mandar), ("Q-Mandar-la-compra-sin-nadie", mandar_nadie),
           ("Q-Pedido-en-el-celular", en_celular), ("Q-Compra-terminada", terminada), ("Q-Reposicion-queda-poco", reposicion)]

if __name__ == "__main__":
    os.makedirs(os.path.join(AQUI, "project"), exist_ok=True)
    for nombre, fn in LAMINAS:
        html = fn(1920)
        open(os.path.join(AQUI, "project", f"{nombre}-1920.dc.html"), "w", encoding="utf-8").write(html)
    print(len(LAMINAS), "láminas")
