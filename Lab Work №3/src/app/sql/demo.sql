BEGIN;
INSERT INTO project VALUES (1,true,false,120,365,10),(2,false,true,120,365,10);
INSERT INTO project_member VALUES
 (1,7,sha256(convert_to('member_demo','UTF8')),true),
 (2,7,sha256(convert_to('member_review','UTF8')),true);
INSERT INTO resource VALUES
 (1,10,'Переговорная',NULL,true,true,true),
 (1,11,'Переносной проектор',10,true,true,true),
 (1,12,'Ноутбук',NULL,true,true,false),
 (1,13,'Колонка в ремонте',NULL,false,true,true),
 (2,10,'Аудитория',NULL,true,true,true);
COMMIT;
