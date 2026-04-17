CREATE TABLE users (
    id INT NOT NULL PRIMARY KEY AUTO_INCREMENT,
    name VARCHAR(30) NOT NULL DEFAULT 'no-name',
    status TINYINT(1) DEFAULT 0 COMMENT '1 -> active, 0 -> inactive'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;



CREATE TABLE api_keys (
    id INT NOT NULL PRIMARY KEY AUTO_INCREMENT,
    user_id INT NOT NULL,
    api_key VARCHAR(60) DEFAULT NULL,
    FOREIGN KEY (user_id) REFERENCES users(id)
        ON DELETE CASCADE
        ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;


CREATE TABLE url_alias (
  id int NOT NULL AUTO_INCREMENT PRIMARY KEY,
  url varchar(30) NOT NULL DEFAULT 'no-name',
  status tinyint(1) DEFAULT '0' COMMENT '1 -> active, 0 -> inactive',
  user_id int NOT NULL,
   FOREIGN KEY (user_id) REFERENCES users(id)
        ON DELETE CASCADE
        ON UPDATE CASCADE
)