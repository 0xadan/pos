<script lang="ts">
  // Cuerpo de «Movimientos de caja» (RF-76, HU-19): tres tarjetas, «Qué pasó en la caja» con filtros por tipo y por
  // usuario (sobre lo ya traído) y, al costado, «Por usuario». Solo presentación: la carga vive en
  // ModalInformeControl.svelte y lib/informeControl.ts.
  import { filasEventos, filasUsuarios, MENSAJE_ERROR_CONTROL, textoVacioControl, tarjetasControl, type EstadoControl } from '../../lib/informeControl'
  import type { TipoEventoControl } from '../../lib/informesApi'
  import Aviso from '../base/Aviso.svelte'
  import EstadoVacio from '../base/EstadoVacio.svelte'
  import FilaBotones from '../base/FilaBotones.svelte'
  import Icono from '../base/Icono.svelte'
  import ListaElegir from '../base/ListaElegir.svelte'
  import Panel from '../base/Panel.svelte'
  import Tarjeta from './Tarjeta.svelte'
  import { MARCO_TABLA, TABLA, TD, TH, TR } from './tabla'

  interface Props {
    estado: EstadoControl
    onReintentar: () => void
  }
  let { estado, onReintentar }: Props = $props()

  type Filtro = 'todo' | TipoEventoControl
  const FILTROS: readonly { id: Filtro; nombre: string }[] = [
    { id: 'todo', nombre: 'Todo' },
    { id: 'CAJON_SIN_VENTA', nombre: 'Cajón sin venta' },
    { id: 'TICKET_CANCELADO', nombre: 'Cancelaciones' },
    { id: 'DESCUENTO', nombre: 'Descuentos' },
    { id: 'ANULACION', nombre: 'Devoluciones' },
  ]

  let filtro = $state<Filtro>('todo')
  let usuario = $state('')

  const informe = $derived(estado.tipo === 'listo' ? estado.informe : null)
  const tarjetas = $derived(tarjetasControl(informe))
  const todos = $derived(informe ? filasEventos(informe) : [])
  const usuarios = $derived(informe ? filasUsuarios(informe) : [])
  const eventos = $derived(todos.filter((e) => (filtro === 'todo' || e.tipoId === filtro) && (usuario === '' || e.usuario === usuario)))
  const opcionesUsuario = $derived([{ id: '', nombre: 'Todos los usuarios' }, ...usuarios.map((u) => ({ id: u.usuario, nombre: u.usuario }))])
  const vacio = $derived(informe !== null && eventos.length === 0)
</script>

{#if estado.tipo === 'error'}
  <!-- Sin datos no se dibujan tarjetas ni tablas. -->
  <Aviso tipo="error" rol="alert" titulo={MENSAJE_ERROR_CONTROL} testid="control-error" class="shrink-0" accion={{ texto: 'Reintentar', onclick: onReintentar, testid: 'control-reintentar' }} />
{:else}
<div class="grid min-h-0 flex-1 grid-cols-1 gap-3 overflow-y-auto xl:grid-cols-[minmax(0,1fr)_20rem] 2xl:grid-cols-[minmax(0,1fr)_25rem] xl:overflow-visible">
  <div class="flex min-h-0 min-w-0 flex-col gap-3">
    <div class="grid shrink-0 grid-cols-3 gap-3">
      {#each tarjetas as t (t.id)}
        <Tarjeta rotulo={t.rotulo} valor={t.cantidad} testid="control-tarjeta-{t.id}" testidValor="control-tarjeta-{t.id}-cantidad">
          {#if t.importe !== null}
            <span class="text-detalle font-semibold text-tinta-suave" data-testid="control-tarjeta-{t.id}-importe">{t.importe}</span>
          {/if}
        </Tarjeta>
      {/each}
    </div>

      <Panel titulo="Qué pasó en la caja" class="min-h-80 flex-1" claseCuerpo="flex min-h-0 flex-col gap-2.5 p-3">
        <div class="flex flex-wrap items-center gap-2">
          <FilaBotones variante="pildoras" opciones={FILTROS} elegido={filtro} onElegir={(f) => (filtro = f)} etiqueta="Tipo de movimiento" testid="control-filtro" />
          <span class="flex-1"></span>
          <ListaElegir etiqueta="Usuario" bind:value={usuario} opciones={opcionesUsuario} data-testid="control-filtro-usuario" class="w-56" />
        </div>
        {#if vacio}
          <EstadoVacio titulo={textoVacioControl(filtro === 'todo' && usuario === '')} texto={filtro === 'todo' && usuario === '' ? 'Probá con otro período.' : 'Probá con otro período u otro filtro.'} testid="control-vacio" />
        {:else if informe === null}
          {#if estado.tipo !== 'invertido'}
            <p class="m-0 py-6 text-center text-tinta-suave" data-testid="control-cargando">
              {estado.tipo === 'incompleto' ? 'Completá las dos fechas.' : 'Cargando informe…'}
            </p>
          {/if}
        {:else}
          <div class={MARCO_TABLA} data-testid="control-tabla">
            <table class={TABLA} aria-label="Movimientos">
              <thead class="sobre-azul">
                <tr>
                  <th scope="col" class="{TH} w-28 2xl:w-30">Cuándo</th>
                  <th scope="col" class="{TH} w-44 2xl:w-58">Qué pasó</th>
                  <th scope="col" class={TH}>Detalle</th>
                  <th scope="col" class="{TH} w-27 text-right">Importe</th>
                  <th scope="col" class="{TH} w-24">Quién</th>
                  <th scope="col" class="{TH} w-24">Autorizó</th>
                </tr>
              </thead>
              <tbody>
                {#each eventos as f (f.clave)}
                  <tr class={TR} data-testid="control-evento">
                    <td class={TD} data-celda>{f.fecha}</td>
                    <td class={TD} data-celda title={f.tipo}>
                      {#if f.tipoId === 'CAJON_SIN_VENTA'}
                        <span class="inline-flex items-center gap-1 text-control font-semibold text-atencion"><Icono nombre="atencion" tamano={14} />{f.tipo}</span>
                      {:else}{f.tipo}{/if}
                    </td>
                    <td class={TD} data-celda title={f.texto}>{f.texto}</td>
                    <td class="{TD} pr-3! text-right font-bold" data-celda>{f.importe}</td>
                    <td class={TD} data-celda title={f.usuario}>{f.usuario}</td>
                    <td class={TD} data-celda title={f.autorizo}>{f.autorizo}</td>
                  </tr>
                {/each}
              </tbody>
            </table>
          </div>
        {/if}
      </Panel>
  </div>

  <Panel titulo="Por usuario" claseCuerpo="flex min-h-0 flex-col gap-2.5 p-3">
    {#if informe !== null && usuarios.length === 0}
      <EstadoVacio titulo="Nadie hizo movimientos en este período." testid="control-usuarios-vacio" />
    {:else}
    <div class={MARCO_TABLA}>
      <table class={TABLA} aria-label="Por usuario">
        <thead class="sobre-azul">
          <tr>
            <th scope="col" class={TH}>Usuario</th>
            <th scope="col" class="{TH} w-12 text-right 2xl:w-14">Cajón</th>
            <th scope="col" class="{TH} w-21 text-right 2xl:w-24">Cancelados</th>
            <th scope="col" class="{TH} w-21 text-right 2xl:w-24">Descuentos</th>
          </tr>
        </thead>
        <tbody>
          {#each usuarios as u (u.usuario)}
            <tr class={TR} data-testid="control-usuario">
              <td class={TD} title={u.usuario}>{u.usuario}</td>
              <td class="{TD} text-right">
                {#if u.destacado}<span class="inline-flex items-center gap-1 text-control font-semibold text-atencion"><Icono nombre="atencion" tamano={13} />{u.cajones}</span>{:else}{u.cajones}{/if}
              </td>
              <td class="{TD} text-right" title="Cancelado {u.cancelado}">{u.cancelados}</td>
              <td class="{TD} text-right" title="Descontado {u.descontado}">{u.descuentos}</td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
    {/if}
  </Panel>
</div>
{/if}
