-- Cria o departamento RH sem gerente
INSERT INTO department (id, name, created_at, updated_at)
VALUES ('019a41fb-212d-79d2-9e89-67a5038c8928', 'RH', now(), now());

-- Cria o colaborador temporário sem departamento inicialmente
INSERT INTO collaborator (id, name, cpf, rg, created_at, updated_at)
VALUES ('019a41fb-4aed-73b2-9ae0-37f813c1d516', 'Temp Admin', '12345678901', '123456789', now(), now());

-- Atualiza o colaborador para vincular ao departamento RH
UPDATE collaborator
SET department_id = '019a41fb-212d-79d2-9e89-67a5038c8928'
WHERE id = '019a41fb-4aed-73b2-9ae0-37f813c1d516';

-- Atualiza o departamento RH para definir o gerente temporario
UPDATE department
SET manager_id = '019a41fb-4aed-73b2-9ae0-37f813c1d516'
WHERE id = '019a41fb-212d-79d2-9e89-67a5038c8928';