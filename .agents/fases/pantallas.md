# §11 — Pantallas: primero el diseño, después el código

Parte de `.agents/ORQUESTADOR.md`; los § son los de su índice. Se lee si la tarea cambia algo visible.

El diseño vigente es el lienzo **«POS desde cero»** (aprobado por el Dueño el 2026-12-23): `docs/diseno/desde-cero/`. Reemplaza a «Mostrador» y «Almacén». Cómo se usa: skill `diseno-pantallas`.

- Una pantalla con lámina se programa igual a la lámina. «Parecido» no alcanza: cada diferencia se corrige o se lista para el Dueño.
- Una pantalla o un estado **sin lámina** se dibuja primero (rol `disenador`, flujo `disenar`) y se aprueba antes de programar.
- **Caja, cobro, ofertas y cierre los aprueba solo el Dueño.** Las demás también, salvo que delegue la decisión: en ese caso se le lista lo que se decidió.
- **Gana el lienzo, también sobre el backend** (Dueño, 2026-12-23): si la lámina dibuja algo que el backend no tiene, se programa el backend; no se recorta la pantalla. No se negocian: seguridad, PIN, idempotencia, centavos y que el cajero no vea costos.
