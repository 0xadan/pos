<script lang="ts">
  // Marco de las pantallas de gestión (T-DIS-06 tanda 0; lienzo Productos, Clientes, Compras, Configuracion,
  // CobrosRecibidos, FacturacionPendiente; guía §2.1): fondo de pantalla completa sin desplazamiento, barra
  // lateral de 248 px y `main` con relleno 20×24 y separación 16. El contenido decide qué se desplaza (una tabla
  // con `flex-1 min-h-0`); si no entra, se desplaza el `main` entero. Dentro de `.caja`: sigue su escala (app.css).
  // Contadores desde los stores que ya usa la caja (sin API nueva). Esc (o la tecla «volver») sin modal abierto
  // y fuera de un campo: de una subpantalla a la lista; de la lista, a la caja (lib/gestion.hashAlVolver). En un
  // campo, el primer Esc suelta el foco y el segundo vuelve.
  import { onMount, type Snippet } from 'svelte'
  import { contarCobrosPendientes } from '../../lib/cobrosRecibidos'
  import { hashAlVolver, type PantallaGestion } from '../../lib/gestion'
  import { esTeclaVolver, teclaUsada } from '../../lib/volver'
  import { cobrosRecibidos } from '../../stores/cobrosRecibidos.svelte'
  import { conexion } from '../../stores/conexion.svelte'
  import { facturacionPendiente } from '../../stores/facturacionPendiente.svelte'
  import { operador } from '../../stores/operador.svelte'
  import { ofertasAlertas } from '../../stores/ofertasAlertas.svelte'
  import { pagosAvisos } from '../../stores/pagosAvisos.svelte'
  import { irA, ruta } from '../../stores/ruta.svelte'
  import { sinGuardar } from '../../stores/sinGuardar.svelte'
  import IndicadorConexion from '../IndicadorConexion.svelte'
  import BarraGestion from './BarraGestion.svelte'
  import ModalSinGuardar from './ModalSinGuardar.svelte'

  let { activa, children }: { activa: PantallaGestion; children: Snippet } = $props()

  const contadores = $derived({
    cobros: contarCobrosPendientes(cobrosRecibidos.estado.cobros, cobrosRecibidos.estado.cuentas),
    facturacion: facturacionPendiente.alertas,
    ofertas: ofertasAlertas.cantidad,
    pagos: pagosAvisos.cantidad,
  })

  onMount(() => {
    // La pantalla de Cobros recibidos ya los carga; las demás los piden una vez para el contador.
    if (activa !== 'cobros-recibidos') void cobrosRecibidos.cargar()
    return facturacionPendiente.observar()
  })

  // Ofertas bajo el piso (CP-60): solo el Dueño (la ruta es vedada al Cajero); si falla, queda en 0 sin aviso.
  $effect(() => {
    if (operador.estado.rol === 'DUENO') {
      void ofertasAlertas.cargar()
      // Pagos a proveedores por vencer (RF-43): también solo el Dueño (el Cajero no pide la ruta y daría 403).
      void pagosAvisos.cargar()
    }
  })

  function esCampo(el: Element | null): boolean {
    return el instanceof HTMLElement && (el.isContentEditable || ['INPUT', 'TEXTAREA', 'SELECT'].includes(el.tagName))
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (teclaUsada(ev) || ev.repeat || !esTeclaVolver(ev)) return
    if (document.querySelector('[role="dialog"], [aria-modal="true"]')) return
    const campo = document.activeElement
    if (esCampo(campo)) {
      // Con el foco en un campo, el primer Esc solo lo suelta (si nadie lo usó); el segundo ya vuelve.
      setTimeout(() => {
        if (!teclaUsada(ev) && document.activeElement === campo) (campo as HTMLElement).blur()
      })
      return
    }
    // Después de que todos los oyentes la vieron: si alguno la usó (cerrar un aviso, un desplegable), no se navega.
    setTimeout(() => {
      if (teclaUsada(ev) || document.querySelector('[role="dialog"], [aria-modal="true"]')) return
      irA(hashAlVolver(activa, ruta.partes))
    })
  }
</script>

<svelte:window onkeydown={alTeclear} />

<div class="caja gestion aro-foco flex h-screen bg-fondo font-caja text-tinta" data-testid="marco-gestion">
  <BarraGestion {activa} {contadores}>
    {#snippet pie()}<IndicadorConexion estado={conexion.estado} />{/snippet}
  </BarraGestion>
  <main class="g-main flex min-h-0 min-w-0 flex-1 flex-col gap-[1em] overflow-y-auto px-[1.5em] py-[1.25em]" data-testid="contenido-gestion">
    {@render children()}
  </main>
</div>

{#if sinGuardar.destino !== null}<ModalSinGuardar />{/if}
