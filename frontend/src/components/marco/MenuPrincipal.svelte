<script lang="ts">
  // Conecta base/MenuLateral con los datos: secciones por rol (RN-21, lib/gestion), avisos desde los stores que ya usa
  // la caja, nombre del local y quién opera. En la caja no pide nada de lo que la caja ya pide: solo lee.
  import { onMount } from 'svelte'
  import { contarCobrosPendientes } from '../../lib/cobrosRecibidos'
  import { crearClienteConfiguracion } from '../../lib/configuracionApi'
  import { navGestionPara, seccionNav, TEXTO_VOLVER_CAJA, type ContadorNav, type PantallaGestion } from '../../lib/gestion'
  import { textoDesdeApertura } from '../../lib/modalesDinero'
  import { crearClienteTurno, type Turno } from '../../lib/turno'
  import { cobrosRecibidos } from '../../stores/cobrosRecibidos.svelte'
  import { conexion } from '../../stores/conexion.svelte'
  import { facturacionPendiente } from '../../stores/facturacionPendiente.svelte'
  import { operador } from '../../stores/operador.svelte'
  import { ofertasAlertas } from '../../stores/ofertasAlertas.svelte'
  import { pagosAvisos } from '../../stores/pagosAvisos.svelte'
  import { api } from '../../stores/sesion.svelte'
  import { turno } from '../../stores/turno.svelte'
  import MenuLateral from '../base/MenuLateral.svelte'
  import type { AvisoMenu, ItemMenuLateral } from '../base/menuLateral'
  import IndicadorConexion from '../IndicadorConexion.svelte'

  let { activa, class: clase = '' }: { activa: PantallaGestion | 'caja'; class?: string } = $props()

  const enCaja = $derived(activa === 'caja')
  let marca = $state('')
  // Turno leído acá solo si nadie lo cargó (se entró directo a una pantalla de gestión): no toca el store de la caja.
  let turnoPropio = $state<Turno | null>(null)
  // Si la PC queda prendida de un día para el otro, «desde las 08:00» pasa a «desde ayer 08:00».
  let ahora = $state(new Date())
  $effect(() => {
    const t = setInterval(() => (ahora = new Date()), 60_000)
    return () => clearInterval(t)
  })

  onMount(() => {
    crearClienteConfiguracion(api)
      .obtener()
      .then((c) => (marca = String(c.comercio.valores.nombre_fantasia ?? '').trim()))
      .catch(() => {})
    if (activa === 'caja') return
    if (turno.estado.carga === 'cargando') {
      crearClienteTurno(api)
        .obtener()
        .then((t) => (turnoPropio = t))
        .catch(() => {})
    }
    // La pantalla de Cobros ya los carga; las demás los piden una vez para el aviso.
    if (activa !== 'cobros-recibidos') void cobrosRecibidos.cargar()
    return facturacionPendiente.observar()
  })

  // Ofertas bajo el piso (CP-60) y pagos por vencer (RF-43): solo el Dueño (al Cajero le darían 403).
  $effect(() => {
    if (!enCaja && operador.estado.rol === 'DUENO') {
      void ofertasAlertas.cargar()
      void pagosAvisos.cargar()
    }
  })

  const items = $derived<ItemMenuLateral[]>([
    { id: 'caja', texto: TEXTO_VOLVER_CAJA, href: '#/', grupo: 'vender', testid: 'volver-a-la-caja' },
    // El Cajero ve Productos, Etiquetas y Clientes en un solo grupo (C-Venta).
    ...navGestionPara(operador.estado.rol).map((i) => (operador.estado.rol === 'CAJERO' && i.id === 'clientes' ? { ...i, grupo: 'productos' as const } : i)),
  ])

  const avisos = $derived.by(() => {
    const valores: Record<ContadorNav, AvisoMenu> = {
      cobros: { valor: contarCobrosPendientes(cobrosRecibidos.estado.cobros, cobrosRecibidos.estado.cuentas), tipo: 'numero' },
      facturacion: { valor: facturacionPendiente.alertas, tipo: 'icono' },
      // El Cajero entra a «Ofertas» solo por Sorteos: sin avisos de márgenes (RN-21).
      ofertas: { valor: operador.estado.rol === 'CAJERO' ? 0 : ofertasAlertas.cantidad, tipo: 'icono' },
      pagos: { valor: pagosAvisos.cantidad, tipo: 'icono' },
    }
    return Object.fromEntries(navGestionPara(operador.estado.rol).flatMap((i) => (i.contador ? [[i.id, valores[i.contador]]] : [])))
  })

  // Sin cargar el operador (todavía) se ve la sesión por defecto.
  const usuario = $derived.by(() => {
    const op = operador.operador
    if (op === null) return 'Dueño'
    const rol = op.rol === 'CAJERO' ? 'Cajero' : 'Dueño'
    const quien = op.nombre === rol ? rol : `${op.nombre} · ${rol}`
    // Después de «Salir del modo Dueño» se tiene que notar (ADR 0133, auditoría U-054).
    return op.rol === 'DUENO' && !op.duenoVerificado ? `${quien} · sin verificar` : quien
  })

  const detalle = $derived.by(() => {
    const t = turno.estado.carga === 'cargando' ? turnoPropio : turno.estado.turno
    if (turno.estado.carga === 'sin_turno') return 'Sin turno abierto'
    if (t === null || t.estado !== 'ABIERTO') return ''
    const desde = textoDesdeApertura(t.apertura, ahora)
    return operador.operador === null || t.usuario.id === operador.operador.usuarioId ? `Turno ${desde}` : `Turno de ${t.usuario.nombre} ${desde}`
  })
</script>

{#snippet conexionPie()}<IndicadorConexion estado={conexion.estado} />{/snippet}

<MenuLateral
  {items}
  activa={activa === 'caja' ? 'caja' : seccionNav(activa)}
  marca={marca || 'Mi local'}
  {avisos}
  {usuario}
  {detalle}
  pie={enCaja ? undefined : conexionPie}
  class="pt-3.5! {clase}"
/>
