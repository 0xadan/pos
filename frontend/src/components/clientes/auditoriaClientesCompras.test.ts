// Auditoría 2026-12-20 (Clientes y Compras): el repo no tiene librería de componentes, así que se vigila la fuente de
// lo que la auditoría arregló; los flujos los cubre Playwright (compras-agenda, caja-clientes, gestion-diseno-b).
import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'

const leer = (ruta: string) => readFileSync(new URL(ruta, import.meta.url), 'utf8')
const C = (f: string) => leer(`./${f}`)
const K = (f: string) => leer(`../compras/${f}`)

describe('bajas con confirmación (Volver con el foco inicial)', () => {
  it('«Dar de baja» un cliente abre la confirmación; el pedido sale solo al confirmar', () => {
    const m = C('ModalCliente.svelte')
    expect(m).toContain('onclick={() => (confirmandoBaja = true)}')
    expect(m).not.toMatch(/onclick=\{[^}]*darDeBaja/)
    expect(m).toContain('<ModalConfirmarSimple')
    expect(m).toContain('!confirmandoBaja')
  })
  it('la confirmación común marca «Volver» con data-foco-inicial', () => {
    expect(leer('../ModalConfirmarSimple.svelte')).toMatch(/data-foco-inicial[^>]*>Volver</)
  })
  it('los modales de confirmación de Compras tienen «Volver» con foco inicial a la izquierda', () => {
    for (const f of ['reposicion/ModalDescartarPedido.svelte', 'reposicion/ModalCerrarPedido.svelte', 'reposicion/ModalEnviarPedido.svelte', 'agenda/ModalConfirmarPago.svelte']) {
      const s = K(f)
      expect(s, f).toMatch(/data-foco-inicial[^>]*>Volver</)
      expect(s, f).toContain('alinearPie="libre"')
    }
  })
  it('el modal de enviar pedido ya no enfoca el botón irreversible', () => {
    expect(K('reposicion/ModalEnviarPedido.svelte')).not.toContain('primario?.focus()')
  })
  it('«Subir otra» confirma si hay trabajo en la revisión', () => {
    const s = K('SubirLista.svelte')
    expect(s).toContain('hayTrabajoEnLista(b.estado)')
    expect(s).toContain('onclick={pedirSubirOtra}')
  })
  it('las ediciones de línea tienen «Cancelar» que solo cierra', () => {
    for (const f of ['ModalEditarLineaLista.svelte', 'ModalEditarLineaBoleta.svelte']) expect(K(f), f).toMatch(/data-testid="editar-cancelar" onclick=\{alCerrar\}/)
  })
})

describe('Clientes', () => {
  it('«Reactivar» ignora el doble toque', () => {
    expect(C('CuentaClientePanel.svelte')).toMatch(/if \(reactivando\) return[\s\S]*finally \{\s*reactivando = false/)
  })
  it('un cliente inexistente muestra «No encontramos ese cliente» con «Volver a la lista»', () => {
    const s = C('CuentaClientePanel.svelte')
    expect(s).toContain('e.estado === 404')
    expect(s).toContain('No encontramos ese cliente')
    expect(s).toContain('Volver a la lista')
  })
  it('cada carga de la lista vuelve a «cargando» y el resumen tiene su contador de secuencia', () => {
    const s = C('ClientesPantalla.svelte')
    expect(s).toMatch(/const mia = \+\+consulta\s+cargando = true/)
    expect(s).toContain('++consultaResumen')
  })
  it('el texto del plazo no fija 30 días', () => {
    expect(C('ResumenClientesPanel.svelte')).not.toContain('Pasados los 30 días')
  })
  it('los botones de la cabecera del panel miden 2.75em', () => {
    expect(C('CuentaClientePanel.svelte')).not.toContain('2.94em')
  })
})

describe('Compras', () => {
  it('los vacíos distinguen «no hay» de «no coincide»', () => {
    expect(K('reposicion/PedidosLista.svelte')).toContain('No hay pedidos con ese filtro.')
    expect(K('agenda/PagosCerrados.svelte')).toContain('No hay pagos cerrados con ese filtro.')
    expect(K('ListaCompras.svelte')).toContain('!cargando && !error && errorRango === null')
  })
  it('«Otro rango» no pide nada sin las dos fechas y las tarjetas del mes muestran «—» si no cargaron', () => {
    const s = K('ListaCompras.svelte')
    expect(s).toContain('errorOtroRango(desde, hasta) !== null')
    expect(s).toContain("mes === null ? '—'")
  })
  it('el aviso de pedido enviado se rearma cuando cambia el texto', () => {
    expect(K('reposicion/PedidoEnviado.svelte')).toMatch(/void aviso\s+avisoCerrado = false/)
  })
  it('anotar un pago pide «Vence» y Pagado/Anular avisan', () => {
    expect(K('agenda/ModalPagoNuevo.svelte')).toContain('Elegí cuándo vence.')
    expect(K('agenda/ModalPagoNuevo.svelte')).toContain('<AvisoGestion tono="aviso"')
    expect(K('agenda/Agenda.svelte')).toContain("'Pago marcado como pagado.'")
    expect(K('agenda/Agenda.svelte')).toContain("'Pago anulado.'")
  })
  it('el borrador dice «Volver» y avisa de una cantidad no válida', () => {
    const s = K('reposicion/PedidoBorrador.svelte')
    expect(s).toContain('data-testid="pedido-volver" onclick={(ev) => void volver(ev)}>Volver</a>')
    expect(s).toContain('Cantidad no válida.')
  })
  it('las casillas de las revisiones tienen área de 2.75em', () => {
    for (const f of ['RevisionBoleta.svelte', 'RevisionLista.svelte']) expect(K(f), f).toContain('<label class="flex size-[2.75em] cursor-pointer items-center justify-center">')
  })
})
