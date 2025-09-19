-- 创建数据库
CREATE DATABASE r1c;

-- 切换到 r1c 数据库 (added)
\c r1c
 
-- 创建学生表
CREATE TABLE Students (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(100) NOT NULL UNIQUE
);
 
-- 创建课程表
CREATE TABLE Courses (
    id SERIAL PRIMARY KEY,
    course_code VARCHAR(20) NOT NULL UNIQUE,
    course_name VARCHAR(200) NOT NULL
);
 
-- 创建选课表
CREATE TABLE Enrollments (
    id SERIAL PRIMARY KEY,
    student_id INT NOT NULL,
    course_id INT NOT NULL,
    FOREIGN KEY (student_id) REFERENCES Students(id) ON DELETE CASCADE,
    FOREIGN KEY (course_id) REFERENCES Courses(id) ON DELETE CASCADE,
    UNIQUE (student_id, course_id)
);
 
-- 插入示例学生数据
INSERT INTO Students (name, email) VALUES
('张三', 'zhangsan@connect.hku.hk'),
('李四', 'lisi@connect.hku.hk'),
('王五', 'wangwu@connect.hku.hk'),
('赵六', 'zhaoliu@connect.hku.hk'),
('钱七', 'qianqi@connect.hku.hk');
 
-- 插入示例课程数据
INSERT INTO Courses (course_code, course_name) VALUES
('COMP1117', 'Computer programming'),
('COMP2119', 'Introduction to data structures and algorithms'),
('COMP2121', 'Discrete mathematics'),
('COMP2396', 'Object-oriented programming and Java'),
('COMP2501', 'Introduction to data science'),
('ENGG1300', 'Fundamental mechanics'),
('ENGG1310', 'Electricity and electronics'),
('FINA1310', 'Corporate finance'),
('FINA2312', 'Advanced corporate finance'),
('FINA2320', 'Investments and portfolio analysis');
 
-- 插入示例选课数据
INSERT INTO Enrollments (student_id, course_id) VALUES
(1, 1), (1, 2), (1, 3), (1, 4),
(2, 1), (2, 5), (2, 6),
(3, 2), (3, 3), (3, 7), (3, 8),
(4, 1), (4, 4), (4, 9),
(5, 2), (5, 5), (5, 10);