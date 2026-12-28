// U-087 (RF-90): el aviso de «sin WhatsApp» del pedido lleva a la ficha del proveedor, donde se carga el número.
// U-072: al crear un proveedor el foco va a «Nombre» (el foco real se ve en e2e/compras.spec.ts). Sin DOM.
import { describe, expect, it } from 'vitest'
import ficha from './FichaProveedorPanel.svelte?raw'
import pedido from './reposicion/PedidoBorrador.svelte?raw'

describe('proveedor: enlace y foco', () => {
  it('el aviso sin teléfono lleva a la ficha', () => {
    const aviso = pedido.split('\n').find((l) => l.includes('testid="enviar-sin-telefono"')) ?? ''
    expect(aviso).toContain("accion={{ texto: 'Ir a su ficha', href: hrefGestion('compras', 'proveedores', p.proveedorId)")
  })
  it('el alta enfoca «Nombre»', () => {
    expect(ficha).toContain('if (id === null) campoNombre?.focus()')
  })
})
