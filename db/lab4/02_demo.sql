-- Только вымышленные данные. Парольные хеши задает cmd/seed.
-- Код записи дружбы специально отличается от ID пользователя.

INSERT INTO users (id, login, password, name, about, sex, role, group_name, access_role) VALUES
    (1, 'admin@example.test', @lab_admin_hash, 'Администратор', 'Учебный администратор', 'Мужской', 'Преподаватель', '', 'admin'),
    (2, 'alex@example.test', @lab_user_hash, 'Алексей Тестов', 'Готовлю лабораторную работу', 'Мужской', 'Студент', 'ДЕМО-1', 'user'),
    (3, 'boris@example.test', @lab_user_hash, 'Борис Примеров', 'Участник учебной беседы', 'Мужской', 'Студент', 'ДЕМО-1', 'user'),
    (4, 'vera@example.test', @lab_user_hash, 'Вера Демонова', 'Новый пользователь без друзей и записей', 'Женский', 'Студент', 'ДЕМО-2', 'user');

INSERT INTO friends (friend_id, users_id, friend_user_id, status) VALUES
    (101, 2, 3, 'accepted'),
    (102, 3, 2, 'accepted'),
    (103, 1, 2, 'invited');

INSERT INTO chats (id, title, is_group, created_by, created_at) VALUES
    (10, NULL, 0, 2, CURRENT_TIMESTAMP - INTERVAL 2 DAY),
    (11, 'Подготовка к лабораторной', 1, 2, CURRENT_TIMESTAMP - INTERVAL 1 DAY);

INSERT INTO users_has_chats (users_id, chats_id) VALUES
    (2, 10), (3, 10), (1, 11), (2, 11), (3, 11);

INSERT INTO messeges (id, text, from_id, chats_id, created_at) VALUES
    (201, 'Привет! Проверим работу личного чата.', 2, 10, CURRENT_TIMESTAMP - INTERVAL 2 DAY),
    (202, 'Привет, сообщение получил.', 3, 10, CURRENT_TIMESTAMP - INTERVAL 2 DAY + INTERVAL 1 MINUTE),
    (203, 'Здесь обсуждаем лабораторную работу.', 2, 11, CURRENT_TIMESTAMP - INTERVAL 1 DAY),
    (204, 'Подготовил тестовые данные.', 3, 11, CURRENT_TIMESTAMP - INTERVAL 1 DAY + INTERVAL 1 MINUTE),
    (205, 'Администратор тоже участвует в беседе.', 1, 11, CURRENT_TIMESTAMP);

INSERT INTO wall (idwall, title, text, users_id, created_at) VALUES
    (301, 'Проверка стены', 'Первая учебная запись Алексея.', 2, CURRENT_TIMESTAMP - INTERVAL 2 DAY),
    (302, 'База данных', 'Тестовая запись Бориса для демонстрации.', 3, CURRENT_TIMESTAMP - INTERVAL 1 DAY);

-- Две исходные тройки ADE из учебного примера.
-- У каждой тройки один пользователь P: автор сообщения, стены и инициатор дружбы.
INSERT INTO interactions (message_id, wall_id, friend_id) VALUES
    (201, 301, 101),
    (202, 302, 102);
