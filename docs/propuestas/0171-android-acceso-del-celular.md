# Propuesta 0171 — Cómo entra el celular al sistema

- Estado: aprobada por el Dueño (2026-12-29); aplicada al maestro (v3.47)
- Detectada en: plan de T-AND1-01 (`docs/tareas/T-AND1-01/02-plan.md`)
- Sección del documento maestro: RNF-04, RF-23, RN-21, 7.2 (`DISPOSITIVO`), CP-104, sección 13 (puntos 3 y 9)

## Motivo

RF-23 y RNF-04 dicen que el celular entra por Tailscale, pero el sistema se pensó para una sola PC. Faltan cuatro definiciones:

1. **Por dónde entra.** Es más seguro que el sistema siga cerrado a la propia PC y que Tailscale le pase los pedidos por una entrada aparte, con menos permisos.
2. **Cuánto vale el PIN del Dueño en un celular.** En la PC se pone una vez y vale hasta salir o reiniciar. En un celular perdido, eso deja todo abierto.
3. **Quién es un celular recién vinculado.** Hoy, «sin operador» quiere decir Dueño.
4. **Restaurar una copia vieja** volvería a habilitar un celular que ya se había dado de baja.

## Texto actual

> RNF-04: «En PC-1 el backend escucha solo en `127.0.0.1`; desde AND-1 también en la interfaz de Tailscale.»

> RN-21: «Vale hasta salir, pasar a un cajero o reiniciar. Se escribe siempre solo para conectar la caja y para cambiar el propio PIN.»

> RN-21, tabla: «| Vincular un celular o dar de baja un dispositivo (RF-23) | Sí | Sí |»

> 7.2, `DISPOSITIVO`: «int operador_usuario_id FK "USUARIO; NULL = sin operador; cambia con el cambio de operador"»

> Sección 13, punto 3: «El backend escucha en `127.0.0.1` (RNF-04).»

> Sección 13, punto 9, final: «…si no lo recuerda, se pone uno nuevo con la frase (RF-26).»

## Texto propuesto

> RNF-04: «El backend escucha **siempre solo en `127.0.0.1`. Los celulares entran por Tailscale, que reenvía sus pedidos a una segunda dirección local con menos permisos: lo que no está habilitado para celulares se rechaza. Conectar la caja y crear el primer PIN se hacen solo en la PC. Sin Tailscale, la caja funciona igual.**»

> RN-21: «Vale hasta salir, pasar a un cajero o reiniciar. **En un celular vale hasta cerrar la app o pasar 15 minutos sin usarla.** Se escribe siempre solo para conectar la caja, para cambiar el propio PIN **y para pedir el código que vincula un celular**.»

> RN-21, tabla: «| Vincular un celular (**`DISPOSITIVO_VINCULADO`**) o dar de baja un dispositivo (**`DISPOSITIVO_REVOCADO`**) (RF-23) | Sí | Sí |»

> RF-23, se agrega: «**Al abrir la app se elige quién la usa y se pone el PIN; hasta entonces no muestra datos. El cajero queda elegido en ese celular hasta salir o cambiar de persona.** Cinco códigos equivocados anulan el código pedido.»

> 7.2, `DISPOSITIVO`: «int operador_usuario_id FK "USUARIO; **en la caja, NULL = el Dueño; en un celular, NULL = nadie eligió todavía y no se puede hacer nada**; cambia con el cambio de operador"»

> Sección 13, punto 3: «El backend escucha en `127.0.0.1` (RNF-04). **El acceso de los celulares se prepara aparte, con Tailscale instalado en la PC y sin vencimiento de clave.**»

> Sección 13, punto 9, se agrega: «**Restaurar una copia desvincula todos los celulares: se vinculan de nuevo.**»

> CP-104, esperado: «Su próximo pedido recibe 401. **La baja queda auditada.**» (hoy: «Su próximo pedido recibe 401 y queda auditado.»; dado de baja, el celular ya no se puede identificar)

## Impacto

- Requisitos / CP: sin números nuevos. CP-104 se aclara.
- Tareas del plan: T-AND1-01 ya lo contempla. Las siguientes suman sus permisos a la lista del celular.
- Código ya hecho: la PC no cambia, salvo que pedir el código para vincular siempre pide el PIN. Sin migración.
- ADR: dos nuevos (entrada del celular; vincular y quién opera), que enmiendan los que el plan enumera.

## Alternativas

- Abrir el sistema en la interfaz de Tailscale, como dice hoy: obliga a renovar el certificado por nuestra cuenta y no separa lo que puede un celular de lo que puede la caja.
- El PIN del Dueño en cada acción: más seguro, pero muy molesto para cambiar varios precios seguidos.
- El PIN como en la PC: cómodo, pero un celular robado con la app abierta tendría todo.
