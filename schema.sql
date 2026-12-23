SET FOREIGN_KEY_CHECKS = 0;

DROP TABLE IF EXISTS daily_store_skins;
DROP TABLE IF EXISTS daily_stores;
DROP TABLE IF EXISTS wishlists;
DROP TABLE IF EXISTS accessory_items;
DROP TABLE IF EXISTS accessory_stores;
DROP TABLE IF EXISTS account_devices;
DROP TABLE IF EXISTS bundles;
DROP TABLE IF EXISTS devices;
DROP TABLE IF EXISTS accounts;
DROP TABLE IF EXISTS skin_chromas;
DROP TABLE IF EXISTS skin_levels;
DROP TABLE IF EXISTS skins;
DROP TABLE IF EXISTS tiers;

SET FOREIGN_KEY_CHECKS = 1;
CREATE TABLE tiers (
  id           INT PRIMARY KEY AUTO_INCREMENT,
  uuid         CHAR(36)     NOT NULL UNIQUE,
  name         VARCHAR(50)  NOT NULL,
  display_name VARCHAR(100) NOT NULL,
  tier_rank    INT          NOT NULL,
  color        CHAR(8)      NOT NULL,
  icon         VARCHAR(500) NOT NULL
);

CREATE TABLE skins (
  id      INT PRIMARY KEY AUTO_INCREMENT,
  uuid    CHAR(36)     NOT NULL UNIQUE,
  name    VARCHAR(255) NOT NULL,
  price   INT          NULL,
  image   VARCHAR(500) NULL,
  video   VARCHAR(500) NULL,
  tier_id INT          NULL,
  FOREIGN KEY (tier_id) REFERENCES tiers(id)
);

CREATE TABLE skin_levels (
  id       INT PRIMARY KEY AUTO_INCREMENT,
  uuid     CHAR(36)     NOT NULL UNIQUE,
  skin_id  INT          NOT NULL,
  level_no INT          NOT NULL,
  name     VARCHAR(255) NOT NULL,
  video    VARCHAR(500) NULL,
  FOREIGN KEY (skin_id) REFERENCES skins(id) ON DELETE CASCADE,
  UNIQUE (skin_id, level_no)
);

CREATE TABLE skin_chromas (
  id      INT PRIMARY KEY AUTO_INCREMENT,
  uuid    CHAR(36)     NOT NULL UNIQUE,
  skin_id INT          NOT NULL,
  name    VARCHAR(255) NOT NULL,
  image   VARCHAR(500) NULL,
  swatch  VARCHAR(500) NULL,
  video   VARCHAR(500) NULL,
  FOREIGN KEY (skin_id) REFERENCES skins(id) ON DELETE CASCADE
);
DROP TABLE IF EXISTS accessory_items;
DROP TABLE IF EXISTS accessory_stores;
DROP TABLE IF EXISTS wishlists;
DROP TABLE IF EXISTS daily_store_skins;
DROP TABLE IF EXISTS daily_stores;
DROP TABLE IF EXISTS account_devices;
DROP TABLE IF EXISTS devices;
DROP TABLE IF EXISTS accounts;
DROP TABLE IF EXISTS bundles;

CREATE TABLE accounts (
  id INT PRIMARY KEY AUTO_INCREMENT,
  access_token CHAR(64) NOT NULL UNIQUE,
  riot_name VARCHAR(100) NOT NULL,
  auth_status  VARCHAR(20)  NOT NULL DEFAULT 'normal',
  push_enabled BOOLEAN      NOT NULL DEFAULT TRUE,
  updated_at   DATETIME     NULL,
  created_at   DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE devices (
  id         INT PRIMARY KEY AUTO_INCREMENT,
  token      VARCHAR(200) NOT NULL UNIQUE,
  created_at DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE account_devices (
  account_id INT NOT NULL,
  device_id  INT NOT NULL,
  PRIMARY KEY (account_id, device_id),
  FOREIGN KEY (account_id) REFERENCES accounts(id) ON DELETE CASCADE,
  FOREIGN KEY (device_id)  REFERENCES devices(id)  ON DELETE CASCADE
);

CREATE TABLE daily_stores (
  id         INT PRIMARY KEY AUTO_INCREMENT,
  account_id INT      NOT NULL,
  store_date DATE     NOT NULL,
  expires_at DATETIME NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  FOREIGN KEY (account_id) REFERENCES accounts(id) ON DELETE CASCADE,
  UNIQUE (account_id, store_date)
);

CREATE TABLE daily_store_skins (
  id       INT PRIMARY KEY AUTO_INCREMENT,
  store_id INT NOT NULL,
  skin_id  INT NOT NULL,
  price    INT NULL,
  position INT NOT NULL,
  FOREIGN KEY (store_id) REFERENCES daily_stores(id) ON DELETE CASCADE,
  FOREIGN KEY (skin_id)  REFERENCES skins(id),
  UNIQUE (store_id, position)
);

CREATE TABLE wishlists (
  id         INT PRIMARY KEY AUTO_INCREMENT,
  account_id INT      NOT NULL,
  skin_id    INT      NOT NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  FOREIGN KEY (account_id) REFERENCES accounts(id) ON DELETE CASCADE,
  FOREIGN KEY (skin_id)    REFERENCES skins(id),
  UNIQUE (account_id, skin_id)
);

CREATE TABLE bundles (
  id               INT PRIMARY KEY AUTO_INCREMENT,
  uuid             CHAR(36)     NOT NULL UNIQUE,
  name             VARCHAR(255) NOT NULL,
  image            VARCHAR(500) NULL,
  expires_at       DATETIME     NULL,
  total_base_price INT          NULL,
  total_price      INT          NULL
);

CREATE TABLE accessory_stores (
  id         INT PRIMARY KEY AUTO_INCREMENT,
  account_id INT      NOT NULL,
  expires_at DATETIME NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  FOREIGN KEY (account_id) REFERENCES accounts(id) ON DELETE CASCADE
);

CREATE TABLE accessory_items (
  id                 INT PRIMARY KEY AUTO_INCREMENT,
  accessory_store_id INT          NOT NULL,
  name               VARCHAR(255) NOT NULL,
  type               VARCHAR(50)  NOT NULL,
  price              INT          NULL,
  quantity           INT          NOT NULL DEFAULT 1,
  image              VARCHAR(500) NULL,
  FOREIGN KEY (accessory_store_id) REFERENCES accessory_stores(id) ON DELETE CASCADE
);