create table ACCOUNTS (
    ID VARCHAR(32) PRIMARY KEY UNIQUE,
    USER_ID VARCHAR(10) NOT NULL,
    TYPE VARCHAR(20) NOT NULL,
    NAME TEXT NOT NULL
);


-- DUMMY DATAS

INSERT INTO ACCOUNTS (ID, USER_ID, TYPE, NAME)
VALUES 
("1", "SIRPI", "Assets", "Bank"),
("2", "SIRPI", "Assets", "Cash"),
("3", "SIRPI", "Liabilities", "Credit Card");
