BEGIN;

CREATE TABLE permissions (
    id          varchar(32) PRIMARY KEY,
    code        varchar(128) NOT NULL,
    description text,
    created_at  timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT permissions_code_not_blank
        CHECK (length(trim(code)) > 0),

    CONSTRAINT permissions_code_lowercase
        CHECK (code = lower(code))
);

CREATE UNIQUE INDEX permissions_code_uidx
    ON permissions (code);


CREATE TABLE roles (
    id          varchar(32) PRIMARY KEY,
    name        varchar(100) NOT NULL,
    description text,
    system_role boolean NOT NULL DEFAULT false,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT roles_name_not_blank
        CHECK (length(trim(name)) > 0)
);

CREATE UNIQUE INDEX roles_name_uidx
    ON roles (lower(name));


CREATE TABLE role_permissions (
    role_id       varchar(32) NOT NULL,
    permission_id varchar(32) NOT NULL,
    created_at    timestamptz NOT NULL DEFAULT now(),

    PRIMARY KEY (
        role_id,
        permission_id
    ),

    CONSTRAINT role_permissions_role_fk
        FOREIGN KEY (role_id)
        REFERENCES roles (id)
        ON DELETE CASCADE,

    CONSTRAINT role_permissions_permission_fk
        FOREIGN KEY (permission_id)
        REFERENCES permissions (id)
        ON DELETE CASCADE
);

CREATE INDEX role_permissions_permission_idx
    ON role_permissions (permission_id);


CREATE TABLE user_roles (
    user_id    varchar(32) NOT NULL,
    role_id    varchar(32) NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),

    PRIMARY KEY (
        user_id,
        role_id
    ),

    CONSTRAINT user_roles_user_fk
        FOREIGN KEY (user_id)
        REFERENCES users (id)
        ON DELETE CASCADE,

    CONSTRAINT user_roles_role_fk
        FOREIGN KEY (role_id)
        REFERENCES roles (id)
        ON DELETE CASCADE
);

CREATE INDEX user_roles_role_idx
    ON user_roles (role_id);

COMMIT;
