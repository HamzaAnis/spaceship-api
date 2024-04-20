CREATE DATABASE IF NOT EXISTS ImperialFleet;

USE ImperialFleet;

CREATE TABLE Users (
    id INT AUTO_INCREMENT PRIMARY KEY,
    username VARCHAR(255) NOT NULL,
    password VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL DEFAULT NULL
);

CREATE TABLE Spaceships (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    class VARCHAR(255) NOT NULL,
    crew INT NOT NULL,
    image VARCHAR(255) NOT NULL,
    value DECIMAL(10, 2) NOT NULL,
    status VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL DEFAULT NULL
);

CREATE TABLE Armament (
    id INT AUTO_INCREMENT PRIMARY KEY,
    spaceship_id INT,
    title VARCHAR(255) NOT NULL,
    qty INT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL DEFAULT NULL,
    FOREIGN KEY (spaceship_id) REFERENCES Spaceships(id)
);

CREATE TABLE UserSpaceships (
    user_id INT,
    spaceship_id INT,
    PRIMARY KEY (user_id, spaceship_id),
    FOREIGN KEY (user_id) REFERENCES Users(id),
    FOREIGN KEY (spaceship_id) REFERENCES Spaceships(id)
);

INSERT INTO Users (username, password) VALUES ('hamza', '$2y$10$8mqYbPkQKq8oCDvpKgbtdOvRwcy8G5CO4/S0Nid0AzcQ84tP5gTzW');

INSERT INTO Spaceships (name, class, crew, image, value, status) VALUES ("Star Destroyer", "Destroyer", 5000, "star_destroyer.png", 10000000.00, "Active");
INSERT INTO Armament (spaceship_id, title, qty) VALUES (1, "Laser Cannons", 60);
INSERT INTO Armament (spaceship_id, title, qty) VALUES (1, "Proton Torpedoes", 20);

INSERT INTO Spaceships (name, class, crew, image, value, status) VALUES ("TIE Fighter", "Fighter", 1, "tie_fighter.png", 150000.00, "Active");
INSERT INTO Armament (spaceship_id, title, qty) VALUES (2, "Laser Cannons", 2);
INSERT INTO Armament (spaceship_id, title, qty) VALUES (2, "Proton Torpedoes", 0);

INSERT INTO Spaceships (name, class, crew, image, value, status) VALUES ("X-Wing", "Fighter", 1, "x_wing.png", 150000.00, "In Repair");
INSERT INTO Armament (spaceship_id, title, qty) VALUES (3, "Laser Cannons", 4);
INSERT INTO Armament (spaceship_id, title, qty) VALUES (3, "Proton Torpedoes", 2);

INSERT INTO Spaceships (name, class, crew, image, value, status) VALUES ("Millennium Falcon", "Freighter", 2, "millennium_falcon.png", 1000000.00, "In Use");
INSERT INTO Armament (spaceship_id, title, qty) VALUES (4, "Laser Cannons", 2);
INSERT INTO Armament (spaceship_id, title, qty) VALUES (4, "Proton Torpedoes", 2);

INSERT INTO UserSpaceships (user_id, spaceship_id) VALUES (1, 1);
INSERT INTO UserSpaceships (user_id, spaceship_id) VALUES (1, 2);
INSERT INTO UserSpaceships (user_id, spaceship_id) VALUES (1, 3);
INSERT INTO UserSpaceships (user_id, spaceship_id) VALUES (1, 4);

