/* sql-formatter-disable */
-- Borrowers of the loans that are migrated: active, with a random password nobody knows,
-- so an administrator must regenerate it to give access (passwordChanged stays FALSE)
INSERT INTO
   users (fullname, username, password, passwordChanged, profile)
VALUES
   ('Godinez Natividad', 'gnatividad.3950b', '$2a$10$VkEVAE0etyx50t/e/chD7e/RGGq4azHLYgEulsZKpBIZlt9pogbW6', FALSE, 'borrower'),
   ('Ramirez Godinez Ramon Edgar', 'rramon.1167b', '$2a$10$R7VRGkrOAlJLlwitUZp2SeBtfahGVcM8iaaHjMNi0BvinxkUaKx6i', FALSE, 'borrower'),
   ('Ana Gisela Vargas Perez', 'avargas.1840b', '$2a$10$qlsDAYK8nPfgdl2je/vYxOqezvyagA2ekDot8EkeiBKehlc9sfddq', FALSE, 'borrower'),
   ('Ana Cristina Gonzales Martinez', 'agonzales.3368b', '$2a$10$3fHJ4yvywf3OtPZkluXiJeH4Dxnil3OFoIaPee98lcs/yj9VAjmgy', FALSE, 'borrower'),
   ('Godinez Salazar Tesi Mercedes', 'gtesi.8732b', '$2a$10$8DQ.DrXCSQfNCF5JkOeP2.SU5/BwDyujCnyuU/lndGQwb/2gx4J/e', FALSE, 'borrower'),
   ('Martinez Duran Sofia', 'mduran.9132b', '$2a$10$uoHb4OrN0WhjS9Rwa38Ec.tA6bLSfFY3q5sTkyU3rzu7RLArOD9oy', FALSE, 'borrower') ON CONFLICT (username) DO NOTHING;
