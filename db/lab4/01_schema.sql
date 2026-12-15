-- Учебная БД на основе ЛР №4. Выполнять в НОВОЙ отдельной базе.
-- Здесь нет DROP, очистки данных или изменений рабочей базы messanger.
-- В Docker база messanger_lab4_part2 создается до выполнения этого файла.
-- Сохранены семь таблиц и ключи ЛР4. Расширения помечены ниже.

SET NAMES utf8mb4;

CREATE TABLE users (
    id INT NOT NULL AUTO_INCREMENT,
    login VARCHAR(45) NOT NULL,
    password VARCHAR(255) NOT NULL,
    name VARCHAR(120) NOT NULL,
    about VARCHAR(255) NULL,
    sex VARCHAR(45) NOT NULL,
    role VARCHAR(45) NULL COMMENT 'Предметный статус: Студент или Преподаватель',
    group_name VARCHAR(45) NULL,
    -- Расширения: существующие аватары и отдельные права доступа.
    avatar_url VARCHAR(255) NOT NULL DEFAULT '',
    access_role ENUM('user', 'admin') NOT NULL DEFAULT 'user',
    PRIMARY KEY (id),
    UNIQUE KEY login_UNIQUE (login)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE chats (
    id INT NOT NULL AUTO_INCREMENT,
    title VARCHAR(255) NULL,
    is_group TINYINT(1) NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    -- Расширения для сохранения управления группой и ее отображения.
    avatar_url VARCHAR(255) NOT NULL DEFAULT '',
    created_by INT NOT NULL,
    PRIMARY KEY (id),
    CONSTRAINT fk_chats_creator FOREIGN KEY (created_by) REFERENCES users (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE friends (
    friend_id INT NOT NULL AUTO_INCREMENT,
    users_id INT NOT NULL,
    status VARCHAR(45) NOT NULL,
    friend_user_id INT NOT NULL,
    PRIMARY KEY (friend_id),
    -- Уточнения ограничений: одна направленная связь между двумя людьми.
    UNIQUE KEY uq_friends_pair (users_id, friend_user_id),
    CONSTRAINT chk_friends_distinct CHECK (users_id <> friend_user_id),
    CONSTRAINT chk_friends_status CHECK (status IN ('invited', 'accepted')),
    CONSTRAINT fk_friends_sender FOREIGN KEY (users_id) REFERENCES users (id),
    CONSTRAINT fk_friends_recipient FOREIGN KEY (friend_user_id) REFERENCES users (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE users_has_chats (
    users_id INT NOT NULL,
    chats_id INT NOT NULL,
    PRIMARY KEY (users_id, chats_id),
    CONSTRAINT fk_members_user FOREIGN KEY (users_id) REFERENCES users (id),
    CONSTRAINT fk_members_chat FOREIGN KEY (chats_id) REFERENCES chats (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE messeges (
    id INT NOT NULL AUTO_INCREMENT,
    text TEXT NOT NULL,
    created_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
    from_id INT NOT NULL,
    chats_id INT NOT NULL,
    attachment_url VARCHAR(255) NULL,
    -- Расширения: метаданные уже существующих файловых вложений.
    attachment_name VARCHAR(255) NULL,
    attachment_type VARCHAR(120) NULL,
    attachment_size BIGINT NOT NULL DEFAULT 0,
    PRIMARY KEY (id),
    KEY idx_messages_chat_date (chats_id, created_at, id),
    CONSTRAINT fk_messages_author FOREIGN KEY (from_id) REFERENCES users (id),
    CONSTRAINT fk_messages_chat FOREIGN KEY (chats_id) REFERENCES chats (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE wall (
    idwall INT NOT NULL AUTO_INCREMENT,
    title VARCHAR(45) NOT NULL,
    text TEXT NOT NULL,
    users_id INT NOT NULL,
    img_scr VARCHAR(255) NULL,
    created_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (idwall),
    CONSTRAINT fk_wall_author FOREIGN KEY (users_id) REFERENCES users (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- Формальная связь из ЛР4, а не журнал всех действий пользователя.
-- Удаление объекта удаляет только соответствующую связь, не другие объекты.
CREATE TABLE interactions (
    message_id INT NOT NULL,
    wall_id INT NOT NULL,
    friend_id INT NOT NULL,
    PRIMARY KEY (message_id, wall_id, friend_id),
    CONSTRAINT fk_interactions_message FOREIGN KEY (message_id) REFERENCES messeges (id) ON DELETE CASCADE,
    CONSTRAINT fk_interactions_wall FOREIGN KEY (wall_id) REFERENCES wall (idwall) ON DELETE CASCADE,
    CONSTRAINT fk_interactions_friend FOREIGN KEY (friend_id) REFERENCES friends (friend_id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
