# Propuesta 0056 — Accesos que faltan o están en el lugar equivocado

- Estado: aprobada (2026-12-18)
- Detectada en: análisis de pantallas y flujos pedido por el Dueño (2026-12-18)
- Sección del documento maestro: ninguna (no cambia requisitos; corrige cómo se llega a pantallas que ya existen)

## Motivo
Tres pantallas ya programadas se alcanzan mal:

1. **Control no está en el menú «Gestión» de la caja.** Está en la barra lateral (`NAV_GESTION`), pero el menú de la caja se escribe aparte (`gruposGestion` en `CajaPC.svelte`) y nadie lo sumó. Desde la caja hay que entrar a otra pantalla cualquiera y recién ahí ir a Control.
2. **«Prueba de memoria» y «Prueba de teclas» están en el menú «Gestión» de la caja**, bajo el título «Ayuda», a la vista del cajero. Son herramientas de instalación (RNF-02, RNF-16/CP-46): se usan una vez y sacan al cajero de la caja si las toca.
3. **«Listas de corredores» (RF-17) no tiene entrada en Compras.** La cabecera de Compras tiene Proveedores, Reposición, Leer boleta y «+ Cargar compra»; a las listas se llega solo por la miga Compras › Proveedores › Listas de corredores.

## Texto actual
El documento maestro no define estos accesos.

## Texto propuesto
Sin cambio en el documento maestro.

1. El menú «Gestión» de la caja se arma desde la misma lista que la barra lateral (`NAV_GESTION` filtrada por rol). Así aparece Control y no vuelve a pasar con la próxima pantalla.
2. Las dos pruebas salen del menú de la caja y pasan a una sección nueva de Configuración, **«Diagnóstico»**, con un renglón de explicación cada una. Las rutas `#/prueba-ram` y `#/prueba-teclas` no cambian.
3. La cabecera de Compras suma el botón **«Listas de corredores»**, y la miga de esa pantalla pasa a ser «Compras › Listas de corredores».

## Impacto
- Requisitos / CP: ninguno. CP-46 (prueba de teclas) sigue igual: solo cambia desde dónde se abre.
- Tareas del plan: los puntos 1 y 3 son chicos y no tocan pantallas de caja, cobro, ofertas ni cierre: los puede aprobar el Dueño delegado como corrección. El punto 2 agrega una sección a Configuración: va con la propuesta 0057.
- Código ya hecho:
  - `CajaPC.svelte` (`gruposGestion`), `lib/gestion.ts`.
  - `views/Configuracion.svelte` y `SECCIONES_CONFIGURACION` (sección 15).
  - `ListaCompras.svelte` (botón) y `SubirLista.svelte`/`ListasCorredores.svelte` (miga).
  - e2e que abren las pruebas desde el menú (`menu-item-prueba-ram`, `menu-item-prueba-teclas`) y `compras.spec.ts`.
- Depende de: nada. El punto 1 queda resuelto de paso si se aplica la 0055.

## Alternativas
- **Punto 2**: dejar las pruebas sin ningún enlace y abrirlas escribiendo la dirección. No lo recomiendo: en Tauri no hay barra de direcciones.
- **Punto 3**: con cinco botones la cabecera de Compras queda cargada; la otra opción es un «Más ▾» como el de Productos, con Proveedores y Listas de corredores adentro. Lo define el dibujo.
