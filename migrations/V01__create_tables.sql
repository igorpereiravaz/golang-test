CREATE TABLE department (
    id uuid PRIMARY KEY,
    name varchar(255) NOT NULL,
    manager_id uuid NULL, -- Permite nulo no início
    parent_department_id uuid NULL,
    created_at timestamptz DEFAULT now(),
    updated_at timestamptz DEFAULT now()
);

CREATE TABLE collaborator (
    id uuid PRIMARY KEY,
    name varchar(255) NOT NULL,
    cpf varchar(14) UNIQUE NOT NULL,
    rg varchar(15) UNIQUE,
    department_id uuid NULL, -- Permite nulo no início, a próxima migration iráadicionar a constraint
    created_at timestamptz DEFAULT now(),
    updated_at timestamptz DEFAULT now()
);