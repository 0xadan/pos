<script lang="ts">
  // Encabezado de la caja (C-Venta): título, modo del teclado siempre a la vista, lo que traba una venta (sin
  // internet, sin conexión, sin facturar, caja cerrada), usuario, «Notas», «Teclas» y «Caja y turno». Ningún
  // control toma el foco (RN-15): el lector sigue escribiendo en Código. Solo presentación.
  import { onMount, type ComponentProps } from 'svelte'
  import { internet, observarInternet } from '../../lib/enLinea.svelte'
  import type { Operador } from '../../lib/operador'
  import type { Turno } from '../../lib/turno'
  import Boton from '../base/Boton.svelte'
  import Icono from '../base/Icono.svelte'
  import IndicadorConexion from '../IndicadorConexion.svelte'
  import IndicadorFacturacion from '../IndicadorFacturacion.svelte'
  import IndicadorModo from '../IndicadorModo.svelte'
  import BotonNotas from './BotonNotas.svelte'
  import CajaResumenTurno from './CajaResumenTurno.svelte'
  import IndicadorOperador from './IndicadorOperador.svelte'
  import MenuCaja, { type GrupoMenuCaja } from './MenuCaja.svelte'

  onMount(() => observarInternet())

  let {
    nombre,
    modo,
    ventanaConCampo = false,
    enPausa = false,
    turno,
    sinTurno = false,
    conexion,
    teclaAyuda = 'H',
    gruposCaja,
    operador = null,
    teclaOperador = 'U',
    notas = 0,
    onAbrirNotas,
    onCambiarOperador,
    onSalirOperador,
    onAbrirAyuda,
    onMenuCerrado,
  }: {
    nombre: string
    modo: ComponentProps<typeof IndicadorModo>['modo']
    /** La ventana abierta tiene campo de código: el lector escribe ahí (RN-15). */
    ventanaConCampo?: boolean
    /** Un menú abierto: la lectura se ignora. */
    enPausa?: boolean
    /** Turno abierto, o null (sin turno, cargando o con error): no hay resumen. */
    turno: Turno | null
    sinTurno?: boolean
    conexion: ComponentProps<typeof IndicadorConexion>['estado']
    teclaAyuda?: string
    gruposCaja: GrupoMenuCaja[]
    /** Quién opera (RF-32); null mientras no cargó: no se dibuja el indicador. */
    operador?: Operador | null
    teclaOperador?: string
    /** Notas pendientes del turno (T-PC4-08). */
    notas?: number
    onAbrirNotas?: () => void
    onCambiarOperador: () => void
    onSalirOperador: () => void
    onAbrirAyuda: () => void
    /** Se cerró un menú por Esc o por tocar afuera: devolver el foco a Código. */
    onMenuCerrado: () => void
  } = $props()

  let menu = $state(false)

  function alternar(): void {
    menu = !menu
    if (!menu) onMenuCerrado()
  }
  function cerrar(devolverFoco: boolean): void {
    menu = false
    if (devolverFoco) onMenuCerrado()
  }
</script>

<header class="relative flex h-13 shrink-0 items-center gap-3 border-b border-linea bg-superficie px-4">
  <h1 class="m-0 text-pantalla font-extrabold">Caja</h1>
  <!-- Con la caja cerrada no hay nada que leer: queda para lectores de pantalla. -->
  <span class={sinTurno ? 'sr-only' : 'contents'}><IndicadorModo {modo} {ventanaConCampo} {enPausa} /></span>
  {#if sinTurno}
    <span class="inline-flex h-7 shrink-0 items-center gap-1.5 rounded-full bg-apagado-fondo px-2.5 text-detalle font-bold whitespace-nowrap text-apagado"><Icono nombre="candado" tamano={14} />Caja cerrada</span>
  {/if}
  {#if !internet.enLinea}
    <span role="status" class="inline-flex h-7 min-w-0 items-center gap-1.5 rounded-full bg-apagado-fondo px-2.5 text-detalle font-bold text-apagado" data-testid="aviso-sin-internet">
      <Icono nombre="sin-internet" tamano={15} /><span class="truncate" title="Sin internet: QR, tarjeta y facturas esperan">Sin internet: QR, tarjeta y facturas esperan</span>
    </span>
  {/if}
  {#if conexion !== 'conectado'}<IndicadorConexion estado={conexion} />{/if}
  <IndicadorFacturacion />
  <!-- Para lectores de pantalla (T-DIS-05, decisión 1). -->
  {#if nombre}<span class="sr-only">{nombre}</span>{/if}
  {#if turno}<CajaResumenTurno {turno} />{/if}

  <div class="min-w-0 flex-1"></div>
  <div class="flex shrink-0 items-center gap-3">
    <!-- El Cajero cambia de usuario desde «Caja y turno» (C-Venta: el nombre queda al pie del menú); acá solo para lectores. -->
    {#if operador?.rol === 'CAJERO'}
      <span class="sr-only" data-testid="indicador-operador">{operador.nombre} · Cajero</span>
    {:else if operador}
      <IndicadorOperador {operador} tecla={teclaOperador} onCambiar={onCambiarOperador} onSalir={onSalirOperador} />
    {/if}
    <BotonNotas cantidad={notas} onAbrir={() => onAbrirNotas?.()} />
    <Boton variante="fantasma" tamano="chico" class="h-8!" sinFoco icono="teclado" atajo={teclaAyuda} data-testid="boton-teclas" onclick={onAbrirAyuda}>Teclas</Boton>
    <MenuCaja etiqueta="Caja y turno" testid="menu-caja-y-cierres" grupos={gruposCaja} abierto={menu} onAlternar={alternar} onCerrar={cerrar} />
  </div>
</header>
