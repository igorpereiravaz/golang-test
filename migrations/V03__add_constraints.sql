ALTER TABLE collaborator
ALTER COLUMN department_id SET NOT NULL;

ALTER TABLE collaborator
ADD CONSTRAINT fk_collab_depart
FOREIGN KEY (department_id) 
REFERENCES department(id);

ALTER TABLE department
ADD CONSTRAINT fk_depart_manager
FOREIGN KEY (manager_id) 
REFERENCES collaborator(id) 
ON DELETE RESTRICT;

ALTER TABLE department
ADD CONSTRAINT fk_depart_parent
FOREIGN KEY (parent_department_id) 
REFERENCES department(id) 
ON DELETE RESTRICT;