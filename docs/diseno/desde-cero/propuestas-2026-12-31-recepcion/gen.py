"""Lo recibido con el celular, en el pedido de la PC (T-AND3-06, RF-98), a 1920 como las láminas de base.

Aprobada por delegación del Dueño el 2026-12-31. Parte de Q-Compra-terminada-1920 (propuestas-2026-12-30-compra-encargada).

Uso: python3 -B gen.py   (escribe project/*.dc.html)
Ver: make lienzo LIENZO=<esta carpeta> SALIDA=<carpeta temporal> PANTALLAS="Q-Pedido-recibido-en-el-celular-1920".
Q-Pedido-segunda-entrega-1920: con una compra ya cargada, la comparación de siempre suma «Con el celular».
"""
import importlib.util, os, sys
AQUI = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.join(AQUI, "..", "src"))

_spec = importlib.util.spec_from_file_location("encargada", os.path.join(AQUI, "..", "propuestas-2026-12-30-compra-encargada", "gen.py"))
ce = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(ce)
from gestion import *  # noqa: E402  piezas del lienzo
from caja import anot  # noqa: E402
from compras import tc, boleta_img, Z_  # noqa: E402


def recibido(_):
    llego = [estado("2 packs", "ok"), estado("2 packs · faltó 1", "at"), estado("1 pack", "ok"), estado("No llegó", "at"), estado("1 pack", "ok")]
    t = tabla([("Producto", None, "l"), ("Pediste", 128, "l"), ("Llegó", 150, "l"), ("Último costo", 110, "r"), ("Estimado", 110, "r")],
              [[n, ce.pediste(c, v), x, co, im] for (n, m, c, u, co, im, v), x in zip(ce.ITEMS, llego)], None, 40, "Productos del pedido")
    fotos = f'<div style="display: flex; gap: 8px"><div style="width: 110px">{boleta_img(130, "boleta-1.jpg")}</div></div>'
    izq = panel(aviso("ok", "Lo recibiste con el celular hoy 11:40.", "Faltaron 2 productos. Falta cargar la compra.") + t + sec("Remito · 1 foto") + fotos
                + anot("«Llegó: cargar la compra» abre con lo recibido y el último costo; lo que no llegó queda afuera. La columna «Llegó» y el aviso están hasta que se carga la compra; "
                       "después va la comparación de siempre. Tocar la foto la abre grande. Si no se cargó ninguna foto, esa parte no está."),
                title=f"{ce.PROV} · pedido de hoy", right=btn("Anular", "danger", None, 32) + btn("Marcar recibido", "sec", None, 32) + btn("Llegó: cargar la compra", "pri", "check", 32))
    return G("Pedido recibido con el celular", Z_, "Compras", tc(2, btn("Pedido nuevo", "sec", "plus", 34)), ce.pedidos_izq("Recibido · falta la compra", "at") + izq)


def segunda(_):
    filas = [("2", "2", estado("Completo", "ok"), "—"), ("3", "1", estado("Faltan 2", "at"), estado("1 pack · faltó 1", "at")), ("1", "1", estado("Completo", "ok"), "—"),
             ("1", "0", estado("Falta 1", "at"), estado("No llegó", "at")), ("1", "1", estado("Completo", "ok"), "—")]
    t = tabla([("Producto", None, "l"), ("Pedido", 90, "r"), ("Recibido", 90, "r"), ("Diferencia", 140, "l"), ("Con el celular", 160, "l")],
              [[i[0], *f] for i, f in zip(ce.ITEMS, filas)], None, 32, "Pedido contra lo recibido")
    izq = panel(aviso("ok", "Lo recibiste con el celular hoy 11:40.", "Faltaron 2 productos. Falta cargar la compra.") + t
                + anot("«Recibido» es lo cargado en compras; «Con el celular», la entrega que falta cargar. La columna está solo si hay una."),
                title=f"{ce.PROV} · pedido de hoy", right=btn("Marcar recibido", "sec", None, 32) + btn("Llegó: cargar la compra", "pri", "check", 32))
    return G("Pedido con una segunda entrega", Z_, "Compras", tc(2, btn("Pedido nuevo", "sec", "plus", 34)), ce.pedidos_izq("Recibido · falta la compra", "at") + izq)


if __name__ == "__main__":
    with open(os.path.join(AQUI, "project", "Q-Pedido-segunda-entrega-1920.dc.html"), "w", encoding="utf-8") as f:
        f.write(segunda(1920))
    with open(os.path.join(AQUI, "project", "Q-Pedido-recibido-en-el-celular-1920.dc.html"), "w", encoding="utf-8") as f:
        f.write(recibido(1920))
