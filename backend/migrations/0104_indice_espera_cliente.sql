-- Las esperas se buscan por cliente (RF-21).
CREATE INDEX espera_transferencia_cc_cliente ON espera_transferencia_cc (cliente_id);
