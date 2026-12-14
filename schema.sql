DROP TABLE IF EXISTS skin_chromas;
DROP TABLE IF EXISTS skin_levels;
DROP TABLE IF EXISTS skins;
DROP TABLE IF EXISTS tiers;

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
