CREATE TABLE IF NOT EXISTS врачи (
    id SERIAL PRIMARY KEY,
    фио VARCHAR(255) NOT NULL,
    логин VARCHAR(100) UNIQUE NOT NULL,
    пароль VARCHAR(255) NOT NULL,
    роль VARCHAR(50) DEFAULT 'doctor',
    активен BOOLEAN DEFAULT true,
    создан TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS пациенты (
    id SERIAL PRIMARY KEY,
    фио VARCHAR(255) NOT NULL,
    дата_рождения DATE,
    пол VARCHAR(10),
    группа_крови VARCHAR(5),
    резус_фактор VARCHAR(5),
    id_врача INTEGER REFERENCES врачи(id),
    создан TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS показатели (
    id SERIAL PRIMARY KEY,
    название VARCHAR(255) NOT NULL,
    единица VARCHAR(50),
    норма_м_мин NUMERIC,
    норма_м_макс NUMERIC,
    норма_ж_мин NUMERIC,
    норма_ж_макс NUMERIC,
    создан TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS анализы (
    id SERIAL PRIMARY KEY,
    id_пациента INTEGER REFERENCES пациенты(id),
    id_врача INTEGER REFERENCES врачи(id),
    дата_анализа DATE,
    время TIME,
    возраст INTEGER,
    примечания TEXT,
    создан TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS результаты (
    id SERIAL PRIMARY KEY,
    id_анализа INTEGER REFERENCES анализы(id),
    id_показателя INTEGER REFERENCES показатели(id),
    значение NUMERIC,
    создан TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS analytics_results (
    id SERIAL PRIMARY KEY,
    patient_id INTEGER NOT NULL,
    analysis_id INTEGER,
    result_summary TEXT,
    status VARCHAR(50) DEFAULT 'processed',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(patient_id, analysis_id)
);

INSERT INTO врачи (фио, логин, пароль, роль) VALUES
('Иванов Иван Иванович', 'doctor1', 'password', 'doctor'),
('Петрова Мария Сергеевна', 'doctor2', 'password', 'doctor')
ON CONFLICT DO NOTHING;

INSERT INTO пациенты (фио, дата_рождения, пол, группа_крови, резус_фактор, id_врача) VALUES
('Сидоров Алексей Петрович', '1990-05-15', 'М', 'A', '+', 1),
('Кузнецова Ольга Владимировна', '1985-11-22', 'Ж', 'B', '-', 1),
('Морозов Дмитрий Игоревич', '2000-03-08', 'М', 'O', '+', 2)
ON CONFLICT DO NOTHING;

INSERT INTO показатели (название, единица, норма_м_мин, норма_м_макс, норма_ж_мин, норма_ж_макс) VALUES
('Гемоглобин', 'г/л', 130, 160, 120, 150),
('Эритроциты', '10^12/л', 4.0, 5.5, 3.8, 5.1),
('Гематокрит', '%', 40, 50, 36, 46),
('MCV', 'фл', 80, 100, 80, 100),
('Тромбоциты', '10^9/л', 150, 400, 150, 400),
('Лейкоциты', '10^9/л', 4.0, 9.0, 4.0, 9.0),
('Нейтрофилы', '10^9/л', 1.8, 7.7, 1.8, 7.7),
('Лимфоциты', '10^9/л', 1.0, 4.0, 1.0, 4.0)
ON CONFLICT DO NOTHING;
