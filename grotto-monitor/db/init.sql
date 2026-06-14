CREATE EXTENSION IF NOT EXISTS timescaledb;

CREATE TABLE grotto_sites (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    location VARCHAR(200),
    rock_type VARCHAR(50),
    created_at TIMESTAMP,
    description TEXT,
    latitude DOUBLE PRECISION,
    longitude DOUBLE PRECISION
);

INSERT INTO grotto_sites (name, location, rock_type, created_at, description, latitude, longitude) VALUES
('敦煌莫高窟', '甘肃省敦煌市', '砂岩', '2024-01-01 00:00:00', '世界文化遗产，以精美壁画和塑像闻名于世，始建于前秦时期', 40.0422, 94.8094),
('云冈石窟', '山西省大同市', '砂岩', '2024-01-01 00:00:00', '世界文化遗产，北魏时期开凿的大型石窟群，造像气势宏伟', 40.1054, 113.1384),
('龙门石窟', '河南省洛阳市', '石灰岩', '2024-01-01 00:00:00', '世界文化遗产，北魏至唐代开凿，石刻艺术精湛', 34.5589, 112.4714),
('麦积山石窟', '甘肃省天水市', '砂岩', '2024-01-01 00:00:00', '世界文化遗产，以泥塑艺术著称，被誉为东方雕塑馆', 34.3833, 105.9833),
('大足石刻', '重庆市大足区', '砂岩', '2024-01-01 00:00:00', '世界文化遗产，唐宋时期石刻艺术代表作，题材丰富', 29.7175, 105.7175),
('响堂山石窟', '河北省邯郸市', '石灰岩', '2024-01-01 00:00:00', '北齐时期皇家石窟，造像风格独特，刻经丰富', 36.4500, 114.1000),
('巩义石窟', '河南省巩义市', '砂岩', '2024-01-01 00:00:00', '北魏至宋代石窟，帝后礼佛图雕刻精美', 34.7500, 112.9500),
('炳灵寺石窟', '甘肃省永靖县', '砂岩', '2024-01-01 00:00:00', '西秦至明代石窟群，保存有最早纪年题记', 35.7500, 103.0500),
('克孜尔石窟', '新疆维吾尔自治区拜城县', '砂岩', '2024-01-01 00:00:00', '中国开凿最早的大型石窟群，龟兹艺术代表', 41.7500, 82.5000),
('须弥山石窟', '宁夏回族自治区固原市', '砂岩', '2024-01-01 00:00:00', '北魏至唐代石窟群，丝绸之路重要遗存', 36.1667, 106.2500);

CREATE TABLE sensors (
    id SERIAL PRIMARY KEY,
    site_id INT REFERENCES grotto_sites(id),
    sensor_code VARCHAR(50) UNIQUE NOT NULL,
    sensor_type VARCHAR(30),
    position_x FLOAT,
    position_y FLOAT,
    position_z FLOAT,
    installed_at TIMESTAMP,
    status VARCHAR(20) DEFAULT 'active',
    baseline_value FLOAT DEFAULT 0
);

INSERT INTO sensors (site_id, sensor_code, sensor_type, position_x, position_y, position_z, installed_at, status, baseline_value) VALUES
(1, 'DH-MGK-T-01', '温度', 12.5, 3.2, 8.1, '2024-01-15 08:00:00', 'active', 0),
(1, 'DH-MGK-H-01', '湿度', 12.5, 3.2, 8.1, '2024-01-15 08:00:00', 'active', 0),
(1, 'DH-MGK-S-01', '表面硬度', 15.0, 5.8, 6.3, '2024-01-15 08:00:00', 'active', 55.0),
(1, 'DH-MGK-C-01', '裂隙宽度', 18.2, 4.5, 7.7, '2024-01-15 08:00:00', 'active', 0),
(2, 'YG-SK-T-01', '温度', 20.0, 6.0, 10.5, '2024-01-16 09:00:00', 'active', 0),
(2, 'YG-SK-H-01', '湿度', 20.0, 6.0, 10.5, '2024-01-16 09:00:00', 'active', 0),
(2, 'YG-SK-S-01', '表面硬度', 22.3, 8.4, 9.0, '2024-01-16 09:00:00', 'active', 58.0),
(2, 'YG-SK-C-01', '裂隙宽度', 25.1, 7.2, 11.3, '2024-01-16 09:00:00', 'active', 0),
(3, 'LM-SK-T-01', '温度', 30.0, 9.0, 15.0, '2024-01-17 08:30:00', 'active', 0),
(3, 'LM-SK-H-01', '湿度', 30.0, 9.0, 15.0, '2024-01-17 08:30:00', 'active', 0),
(3, 'LM-SK-S-01', '表面硬度', 33.5, 11.2, 13.8, '2024-01-17 08:30:00', 'active', 62.0),
(3, 'LM-SK-C-01', '裂隙宽度', 35.8, 10.5, 16.2, '2024-01-17 08:30:00', 'active', 0),
(4, 'MJS-SK-T-01', '温度', 8.0, 2.5, 5.0, '2024-01-18 10:00:00', 'active', 0),
(4, 'MJS-SK-H-01', '湿度', 8.0, 2.5, 5.0, '2024-01-18 10:00:00', 'active', 0),
(4, 'MJS-SK-S-01', '表面硬度', 10.5, 4.3, 3.8, '2024-01-18 10:00:00', 'active', 52.0),
(4, 'MJS-SK-C-01', '裂隙宽度', 12.0, 3.6, 6.1, '2024-01-18 10:00:00', 'active', 0),
(5, 'DZ-SK-T-01', '温度', 28.0, 7.5, 12.0, '2024-01-19 09:30:00', 'active', 0),
(5, 'DZ-SK-H-01', '湿度', 28.0, 7.5, 12.0, '2024-01-19 09:30:00', 'active', 0),
(5, 'DZ-SK-S-01', '表面硬度', 30.5, 9.8, 10.5, '2024-01-19 09:30:00', 'active', 56.0),
(5, 'DZ-SK-C-01', '裂隙宽度', 32.3, 8.6, 13.7, '2024-01-19 09:30:00', 'active', 0),
(6, 'XTS-SK-T-01', '温度', 16.0, 4.8, 9.0, '2024-01-20 08:00:00', 'active', 0),
(6, 'XTS-SK-H-01', '湿度', 16.0, 4.8, 9.0, '2024-01-20 08:00:00', 'active', 0),
(6, 'XTS-SK-S-01', '表面硬度', 18.5, 6.9, 7.5, '2024-01-20 08:00:00', 'active', 60.0),
(6, 'XTS-SK-C-01', '裂隙宽度', 20.2, 5.7, 10.0, '2024-01-20 08:00:00', 'active', 0),
(7, 'GY-SK-T-01', '温度', 24.0, 5.5, 11.0, '2024-01-21 09:00:00', 'active', 0),
(7, 'GY-SK-H-01', '湿度', 24.0, 5.5, 11.0, '2024-01-21 09:00:00', 'active', 0),
(7, 'GY-SK-S-01', '表面硬度', 26.8, 7.6, 9.2, '2024-01-21 09:00:00', 'active', 54.0),
(7, 'GY-SK-C-01', '裂隙宽度', 28.5, 6.3, 12.4, '2024-01-21 09:00:00', 'active', 0),
(8, 'BLS-SK-T-01', '温度', 6.0, 2.0, 4.5, '2024-01-22 10:00:00', 'active', 0),
(8, 'BLS-SK-H-01', '湿度', 6.0, 2.0, 4.5, '2024-01-22 10:00:00', 'active', 0),
(8, 'BLS-SK-S-01', '表面硬度', 8.5, 3.8, 3.2, '2024-01-22 10:00:00', 'active', 53.0),
(8, 'BLS-SK-C-01', '裂隙宽度', 10.0, 3.1, 5.8, '2024-01-22 10:00:00', 'active', 0),
(9, 'KZE-SK-T-01', '温度', 14.0, 3.5, 7.5, '2024-01-23 08:00:00', 'active', 0),
(9, 'KZE-SK-H-01', '湿度', 14.0, 3.5, 7.5, '2024-01-23 08:00:00', 'active', 0),
(9, 'KZE-SK-S-01', '表面硬度', 16.5, 5.6, 6.0, '2024-01-23 08:00:00', 'active', 57.0),
(9, 'KZE-SK-C-01', '裂隙宽度', 18.8, 4.9, 8.3, '2024-01-23 08:00:00', 'active', 0),
(10, 'XMS-SK-T-01', '温度', 22.0, 4.2, 8.0, '2024-01-24 09:00:00', 'active', 0),
(10, 'XMS-SK-H-01', '湿度', 22.0, 4.2, 8.0, '2024-01-24 09:00:00', 'active', 0),
(10, 'XMS-SK-S-01', '表面硬度', 24.5, 6.3, 6.8, '2024-01-24 09:00:00', 'active', 59.0),
(10, 'XMS-SK-C-01', '裂隙宽度', 26.2, 5.1, 9.5, '2024-01-24 09:00:00', 'active', 0);

CREATE TABLE monitoring_data (
    time TIMESTAMPTZ NOT NULL,
    sensor_id INT NOT NULL REFERENCES sensors(id),
    site_id INT NOT NULL,
    value DOUBLE PRECISION NOT NULL
);

SELECT create_hypertable('monitoring_data', 'time', chunk_time_interval => INTERVAL '1 day');

CREATE TABLE protection_materials (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100),
    category VARCHAR(50),
    penetration_depth DOUBLE PRECISION,
    breathability DOUBLE PRECISION,
    weathering_resistance DOUBLE PRECISION,
    compatibility DOUBLE PRECISION,
    cost DOUBLE PRECISION,
    durability_years DOUBLE PRECISION,
    description TEXT
);

INSERT INTO protection_materials (name, category, penetration_depth, breathability, weathering_resistance, compatibility, cost, durability_years, description) VALUES
('有机硅防水剂', '防水', 2.0, 0.85, 0.70, 0.90, 120, 15, '有机硅类防水材料，渗透性好，对砂岩和石灰岩均有良好兼容性，能有效防止水分侵入'),
('纳米石灰加固剂', '加固', 3.5, 0.90, 0.75, 0.95, 280, 20, '纳米级氢氧化钙分散液，与石灰岩基底高度兼容，可深层渗透加固风化层'),
('环氧树脂', '加固', 1.5, 0.30, 0.85, 0.50, 200, 25, '高强度加固材料，粘结力强但透气性差，适用于结构性加固修复'),
('硅丙烯酸树脂', '防护', 2.5, 0.75, 0.80, 0.85, 150, 12, '硅改性丙烯酸树脂，兼具有机硅的疏水性和丙烯酸的耐候性'),
('氟碳涂料', '防护', 0.5, 0.60, 0.95, 0.70, 500, 30, '氟碳树脂涂层，耐候性极佳，适用于表面防护，成本较高'),
('纳米TiO2光催化涂层', '防护', 1.0, 0.70, 0.90, 0.80, 350, 10, '纳米二氧化钛光催化材料，可降解表面污染物，自清洁效果好'),
('改性硅酸乙酯', '加固', 4.0, 0.95, 0.65, 0.85, 180, 8, '硅酸乙酯改性加固剂，透气性优异，能深度渗透但耐候性一般'),
('聚氨酯防护剂', '防护', 2.0, 0.50, 0.80, 0.60, 160, 18, '聚氨酯类防护涂层，柔韧性好，耐磨损，但透气性中等');

CREATE TABLE alerts (
    id SERIAL PRIMARY KEY,
    site_id INT REFERENCES grotto_sites(id),
    sensor_id INT REFERENCES sensors(id),
    alert_type VARCHAR(50),
    severity VARCHAR(20),
    message TEXT,
    value DOUBLE PRECISION,
    threshold DOUBLE PRECISION,
    triggered_at TIMESTAMPTZ NOT NULL,
    acknowledged BOOLEAN DEFAULT FALSE
);

CREATE TABLE alert_thresholds (
    id SERIAL PRIMARY KEY,
    sensor_type VARCHAR(50) UNIQUE,
    threshold_value DOUBLE PRECISION,
    threshold_percent DOUBLE PRECISION,
    description TEXT
);

INSERT INTO alert_thresholds (sensor_type, threshold_value, threshold_percent, description) VALUES
('裂隙宽度', 0.5, NULL, '裂隙宽度超过0.5mm触发告警'),
('表面硬度', NULL, 20, '表面硬度下降超过20%触发告警');

CREATE INDEX idx_monitoring_data_time ON monitoring_data (time DESC);
CREATE INDEX idx_monitoring_data_sensor_id ON monitoring_data (sensor_id);
CREATE INDEX idx_monitoring_data_site_id ON monitoring_data (site_id);

CREATE MATERIALIZED VIEW monitoring_hourly
WITH (timescaledb.continuous) AS
SELECT
    time_bucket('1 hour', time) AS bucket,
    sensor_id,
    site_id,
    avg(value) AS avg_value,
    min(value) AS min_value,
    max(value) AS max_value
FROM monitoring_data
GROUP BY bucket, sensor_id, site_id
WITH NO DATA;

SELECT add_continuous_aggregate_policy('monitoring_hourly',
    start_offset => INTERVAL '3 hours',
    end_offset => INTERVAL '1 hour',
    schedule_interval => INTERVAL '1 hour');

ALTER TABLE monitoring_data SET (
    timescaledb.compress,
    timescaledb.compress_segmentby = 'site_id, sensor_id',
    timescaledb.compress_orderby = 'time DESC'
);

SELECT add_compression_policy('monitoring_data',
    compress_after => INTERVAL '7 days',
    schedule_interval => INTERVAL '1 day',
    if_not_exists => TRUE
);

ALTER TABLE monitoring_data SET (
    timescaledb.compress_chunk_time_interval = '1 day'
);

CREATE EXTENSION IF NOT EXISTS pg_stat_statements;

ALTER SYSTEM SET shared_preload_libraries = 'timescaledb,pg_stat_statements';
ALTER SYSTEM SET work_mem = '64MB';
ALTER SYSTEM SET maintenance_work_mem = '512MB';
ALTER SYSTEM SET effective_cache_size = '4GB';
ALTER SYSTEM SET max_wal_size = '4GB';
ALTER SYSTEM SET checkpoint_completion_target = 0.9;

CREATE INDEX IF NOT EXISTS idx_monitoring_data_time_sensor ON monitoring_data (time DESC, sensor_id);
CREATE INDEX IF NOT EXISTS idx_monitoring_data_time_site ON monitoring_data (time DESC, site_id);

CREATE OR REPLACE VIEW monitoring_summary AS
SELECT
    gs.id AS site_id,
    gs.name AS site_name,
    COUNT(DISTINCT s.id) AS sensor_count,
    COUNT(md.*) AS total_records,
    MIN(md.time) AS earliest_record,
    MAX(md.time) AS latest_record
FROM grotto_sites gs
LEFT JOIN sensors s ON s.site_id = gs.id
LEFT JOIN monitoring_data md ON md.site_id = gs.id
GROUP BY gs.id, gs.name
ORDER BY gs.id;

CREATE OR REPLACE FUNCTION get_site_latest_data(p_site_id INT)
RETURNS TABLE (
    sensor_id INT,
    sensor_code VARCHAR,
    sensor_type VARCHAR,
    latest_time TIMESTAMPTZ,
    latest_value DOUBLE PRECISION
) AS $$
BEGIN
    RETURN QUERY
    SELECT DISTINCT ON (s.id)
        s.id,
        s.sensor_code,
        s.sensor_type,
        md.time,
        md.value
    FROM sensors s
    LEFT JOIN monitoring_data md ON md.sensor_id = s.id
    WHERE s.site_id = p_site_id
    ORDER BY s.id, md.time DESC;
END;
$$ LANGUAGE plpgsql;

CREATE TABLE pigments (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    chinese_name VARCHAR(100),
    color_code VARCHAR(20),
    type VARCHAR(50),
    created_at TIMESTAMP,
    description TEXT
);

INSERT INTO pigments (name, chinese_name, color_code, type, created_at, description) VALUES
('Lead White', '铅白', '#F5F5DC', '无机颜料', '2024-01-01 00:00:00', '古代常用白色颜料，碱式碳酸铅，耐久性较好但易被硫化物污染'),
('Vermilion', '朱砂', '#E34234', '无机颜料', '2024-01-01 00:00:00', '硫化汞，红色颜料，色彩鲜艳稳定，古代壁画主要红色颜料'),
('Ochre', '赭石', '#CC7722', '无机颜料', '2024-01-01 00:00:00', '氧化铁类颜料，黄色至红色，耐久性极好'),
('Malachite', '石绿', '#0BDA51', '无机颜料', '2024-01-01 00:00:00', '碱式碳酸铜，绿色颜料，古代壁画主要绿色颜料'),
('Azurite', '石青', '#1E90FF', '无机颜料', '2024-01-01 00:00:00', '碱性碳酸铜，蓝色颜料，色彩鲜艳但遇酸易分解'),
('Lapis Lazuli', '群青', '#120A8F', '无机颜料', '2024-01-01 00:00:00', '天然青金石磨制，珍贵蓝色颜料，耐久性好'),
('Realgar', '雄黄', '#FF4500', '无机颜料', '2024-01-01 00:00:00', '硫化砷，橘红色颜料，有毒，古代用于防腐和绘画'),
('Orpiment', '雌黄', '#FFD700', '无机颜料', '2024-01-01 00:00:00', '三硫化二砷，黄色颜料，有毒，耐久性一般'),
('Soot', '墨黑', '#0A0A0A', '碳质颜料', '2024-01-01 00:00:00', '碳黑，黑色颜料，主要成分为无定形碳，化学性质稳定'),
('Bone Black', '骨黑', '#292421', '碳质颜料', '2024-01-01 00:00:00', '动物骨炭烧制，深黑色颜料，含磷酸钙成分'),
('Indigo', '靛蓝', '#4B0082', '有机颜料', '2024-01-01 00:00:00', '植物提取蓝色染料，耐光性较差，易褪色'),
('Madder Lake', '茜草红', '#A50F15', '有机颜料', '2024-01-01 00:00:00', '茜草提取红色染料，有机物，易受光照和湿度影响'),
('Gamboge', '藤黄', '#E49B0F', '有机颜料', '2024-01-01 00:00:00', '树脂类黄色颜料，溶于水，耐光性中等'),
('Cinnabar', '丹砂', '#E63E2A', '无机颜料', '2024-01-01 00:00:00', '天然硫化汞矿物，红色颜料，色泽纯正耐久');

CREATE TABLE pigment_spectra (
    id SERIAL PRIMARY KEY,
    pigment_id INT REFERENCES pigments(id),
    wavelength DOUBLE PRECISION,
    absorption_coeff DOUBLE PRECISION,
    scattering_coeff DOUBLE PRECISION,
    reflectance DOUBLE PRECISION,
    created_at TIMESTAMP
);

INSERT INTO pigment_spectra (pigment_id, wavelength, absorption_coeff, scattering_coeff, reflectance, created_at)
SELECT 
    p.id,
    w.wavelength,
    CASE p.id
        WHEN 1 THEN 0.05 + 0.02*SIN(w.wavelength/100)
        WHEN 2 THEN CASE WHEN w.wavelength < 600 THEN 0.8 - 0.001*w.wavelength ELSE 0.1 END
        WHEN 3 THEN 0.3 + 0.0005*w.wavelength
        WHEN 4 THEN CASE WHEN w.wavelength > 500 AND w.wavelength < 560 THEN 0.05 ELSE 0.6 END
        WHEN 5 THEN CASE WHEN w.wavelength > 440 AND w.wavelength < 500 THEN 0.08 ELSE 0.55 END
        WHEN 6 THEN CASE WHEN w.wavelength > 450 AND w.wavelength < 480 THEN 0.1 ELSE 0.7 END
        WHEN 7 THEN CASE WHEN w.wavelength > 580 AND w.wavelength < 620 THEN 0.1 ELSE 0.5 END
        WHEN 8 THEN CASE WHEN w.wavelength > 560 AND w.wavelength < 600 THEN 0.08 ELSE 0.45 END
        WHEN 9 THEN 0.85
        WHEN 10 THEN 0.75
        WHEN 11 THEN CASE WHEN w.wavelength > 400 AND w.wavelength < 460 THEN 0.1 ELSE 0.6 END
        WHEN 12 THEN CASE WHEN w.wavelength > 680 AND w.wavelength < 720 THEN 0.1 ELSE 0.55 END
        WHEN 13 THEN CASE WHEN w.wavelength > 560 AND w.wavelength < 600 THEN 0.12 ELSE 0.4 END
        WHEN 14 THEN CASE WHEN w.wavelength < 610 THEN 0.75 - 0.001*w.wavelength ELSE 0.12 END
    END AS absorption_coeff,
    CASE p.id
        WHEN 1 THEN 0.6
        WHEN 2 THEN 0.4
        WHEN 3 THEN 0.5
        WHEN 4 THEN 0.45
        WHEN 5 THEN 0.42
        WHEN 6 THEN 0.38
        WHEN 7 THEN 0.35
        WHEN 8 THEN 0.36
        WHEN 9 THEN 0.15
        WHEN 10 THEN 0.18
        WHEN 11 THEN 0.3
        WHEN 12 THEN 0.28
        WHEN 13 THEN 0.32
        WHEN 14 THEN 0.41
    END AS scattering_coeff,
    CASE p.id
        WHEN 1 THEN 0.9 - 0.05*SIN(w.wavelength/80)
        WHEN 2 THEN CASE WHEN w.wavelength < 600 THEN 0.15 ELSE 0.75 END
        WHEN 3 THEN 0.5 - 0.0003*w.wavelength
        WHEN 4 THEN CASE WHEN w.wavelength > 500 AND w.wavelength < 560 THEN 0.85 ELSE 0.25 END
        WHEN 5 THEN CASE WHEN w.wavelength > 440 AND w.wavelength < 500 THEN 0.82 ELSE 0.28 END
        WHEN 6 THEN CASE WHEN w.wavelength > 450 AND w.wavelength < 480 THEN 0.8 ELSE 0.2 END
        WHEN 7 THEN CASE WHEN w.wavelength > 580 AND w.wavelength < 620 THEN 0.78 ELSE 0.3 END
        WHEN 8 THEN CASE WHEN w.wavelength > 560 AND w.wavelength < 600 THEN 0.8 ELSE 0.35 END
        WHEN 9 THEN 0.05
        WHEN 10 THEN 0.08
        WHEN 11 THEN CASE WHEN w.wavelength > 400 AND w.wavelength < 460 THEN 0.75 ELSE 0.3 END
        WHEN 12 THEN CASE WHEN w.wavelength > 680 AND w.wavelength < 720 THEN 0.78 ELSE 0.32 END
        WHEN 13 THEN CASE WHEN w.wavelength > 560 AND w.wavelength < 600 THEN 0.76 ELSE 0.38 END
        WHEN 14 THEN CASE WHEN w.wavelength < 610 THEN 0.2 ELSE 0.72 END
    END AS reflectance,
    '2024-01-01 00:00:00'
FROM pigments p
CROSS JOIN (
    SELECT generate_series(400, 700, 10) AS wavelength
) w;

CREATE TABLE cave_environments (
    id SERIAL PRIMARY KEY,
    site_id INT REFERENCES grotto_sites(id),
    cave_name VARCHAR(100),
    volume DOUBLE PRECISION,
    ventilation_rate DOUBLE PRECISION,
    entrance_area DOUBLE PRECISION,
    max_capacity_est INT,
    created_at TIMESTAMP
);

INSERT INTO cave_environments (site_id, cave_name, volume, ventilation_rate, entrance_area, max_capacity_est, created_at) VALUES
(1, '第17窟 (三层楼)', 8500.0, 0.4, 12.0, 25, '2024-01-01 00:00:00'),
(1, '第96窟 (北大像)', 12000.0, 0.3, 15.0, 35, '2024-01-01 00:00:00'),
(1, '第257窟 (九色鹿)', 6200.0, 0.5, 10.0, 20, '2024-01-01 00:00:00'),
(2, '第5窟', 4500.0, 0.6, 8.0, 18, '2024-01-01 00:00:00'),
(2, '第6窟', 5800.0, 0.45, 10.0, 22, '2024-01-01 00:00:00'),
(3, '奉先寺', 15000.0, 0.7, 25.0, 50, '2024-01-01 00:00:00'),
(3, '宾阳洞', 7200.0, 0.5, 12.0, 28, '2024-01-01 00:00:00'),
(4, '第4窟', 3800.0, 0.55, 9.0, 15, '2024-01-01 00:00:00'),
(4, '第13窟', 4200.0, 0.5, 8.5, 16, '2024-01-01 00:00:00'),
(5, '宝顶山', 8000.0, 0.6, 18.0, 30, '2024-01-01 00:00:00');

CREATE TABLE ancient_protection_techs (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    chinese_name VARCHAR(100),
    dynasty VARCHAR(50),
    category VARCHAR(50),
    materials TEXT,
    procedure TEXT,
    historical_records TEXT,
    created_at TIMESTAMP,
    longevity_years INT,
    effectiveness_score DOUBLE PRECISION
);

INSERT INTO ancient_protection_techs (name, chinese_name, dynasty, category, materials, procedure, historical_records, created_at, longevity_years, effectiveness_score) VALUES
('Gold Leaf Application', '贴金技艺', '唐代', '表面装饰', '纯金箔、骨胶、桐油', '1. 基底打磨平整，2. 涂刷骨胶底，3. 趁湿贴金箔，4. 压平压实，5. 刷桐油封护', '敦煌藏经洞文献记载唐代工匠使用金箔装饰佛像，莫高窟第57窟（美人窟）保存有完整唐代贴金壁画', '2024-01-01 00:00:00', 1300, 0.78),
('Lacquer Coating', '髹漆防护', '宋代', '表面封护', '大漆、桐油、砖瓦灰', '1. 生漆过滤提纯，2. 逐层涂刷，每层阴干后打磨，3. 最后推光上蜡', '《营造法式》记载宋代建筑彩画保护技术，少林寺宋代壁画采用髹漆防护保存至今', '2024-01-01 00:00:00', 900, 0.72),
('Mud Reinforcement', '泥层加固', '北魏', '结构加固', '澄泥、麻纤维、糯米汁、石灰', '1. 选用优质黏土澄滤，2. 加入麻纤维增加韧性，3. 糯米汁调合增加粘性，4. 分层夯实加固', '云冈石窟北魏时期洞窟采用泥层加固技法，龙门石窟宾阳洞有北魏加固层遗存', '2024-01-01 00:00:00', 1500, 0.68),
('Alum Treatment', '明矾固色', '明代', '颜料加固', '明矾、水、桃胶', '1. 明矾溶于温水，2. 加入桃胶增加附着力，3. 软毛刷均匀涂刷画面，4. 阴干后上蜡', '明代《装潢志》记载字画装裱固色技术，故宫藏明代书画采用明矾固色保存较好', '2024-01-01 00:00:00', 600, 0.65),
('Wax Sealing', '蜡封保护', '汉代', '防水封护', '蜂蜡、松香、芝麻油', '1. 蜂蜡与松香混合加热熔化，2. 加入少量芝麻油调节硬度，3. 涂刷于壁画表面，4. 炭火烘烤使蜡渗入', '马王堆汉墓出土漆器采用蜡封技术，新疆克孜尔石窟部分壁画有古代蜡封痕迹', '2024-01-01 00:00:00', 2000, 0.82),
('Wooden Frame Support', '木构支撑', '唐代', '结构加固', '柏木、铁钉、木楔', '1. 选用耐腐蚀柏木，2. 制作框架贴合岩壁，3. 铁钉固定，木楔调整松紧', '敦煌莫高窟唐代木构栈道及窟檐，佛光寺唐代木构建筑采用类似技术', '2024-01-01 00:00:00', 1200, 0.62),
('Rice Paste Adhesive', '浆糊粘接', '元代', '层间粘接', '糯米、白矾、川椒', '1. 糯米浸泡磨浆，2. 加入白矾防腐，川椒防虫，3. 慢火熬制，4. 分层粘接壁画地仗层', '《辍耕录》记载元代浆糊制作工艺，永乐宫元代壁画地仗层使用糯米浆糊', '2024-01-01 00:00:00', 700, 0.70),
('Plant Dye Fixation', '植物染料固色', '宋代', '颜料处理', '皂矾、五倍子、乌梅', '1. 植物染料提取后加入皂矾，2. 五倍子增加色牢度，3. 乌梅调节pH值', '《天工开物》记载染料固色技术，大足石刻宋代彩绘有植物染料固色痕迹', '2024-01-01 00:00:00', 800, 0.58);

CREATE TABLE ancient_tech_sites (
    id SERIAL PRIMARY KEY,
    ancient_tech_id INT REFERENCES ancient_protection_techs(id),
    site_id INT REFERENCES grotto_sites(id),
    evidence TEXT,
    created_at TIMESTAMP
);

INSERT INTO ancient_tech_sites (ancient_tech_id, site_id, evidence, created_at) VALUES
(1, 1, '莫高窟第57窟、217窟保存有唐代贴金壁画', '2024-01-01 00:00:00'),
(1, 2, '云冈石窟第6窟佛像残存有贴金痕迹', '2024-01-01 00:00:00'),
(1, 3, '龙门石窟奉先寺卢舍那大佛背光有贴金残迹', '2024-01-01 00:00:00'),
(2, 5, '大足石刻部分宋代造像有髹漆层遗存', '2024-01-01 00:00:00'),
(3, 2, '云冈石窟第18窟发现北魏泥层加固层', '2024-01-01 00:00:00'),
(3, 9, '克孜尔石窟第17窟有古代泥层加固痕迹', '2024-01-01 00:00:00'),
(4, 1, '敦煌研究院藏敦煌文书中有明代固色记载', '2024-01-01 00:00:00'),
(5, 1, '莫高窟第16窟发现古代蜡封层残片', '2024-01-01 00:00:00'),
(5, 9, '克孜尔石窟部分壁画检测出蜡质成分', '2024-01-01 00:00:00'),
(6, 1, '莫高窟现存唐代木构窟檐5座', '2024-01-01 00:00:00'),
(7, 4, '麦积山石窟第4窟壁画地仗层检测出糯米成分', '2024-01-01 00:00:00'),
(8, 5, '大足石刻宝顶山石刻检测出植物染料成分', '2024-01-01 00:00:00');

CREATE TABLE modern_protection_techs (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    category VARCHAR(50),
    materials TEXT,
    effectiveness_score DOUBLE PRECISION,
    durability_years INT,
    cost DOUBLE PRECISION,
    created_at TIMESTAMP
);

INSERT INTO modern_protection_techs (name, category, materials, effectiveness_score, durability_years, cost, created_at) VALUES
('纳米石灰加固', '结构加固', '纳米氢氧化钙分散液', 0.85, 25, 280, '2024-01-01 00:00:00'),
('有机硅防水', '表面封护', '硅烷、硅氧烷', 0.78, 15, 150, '2024-01-01 00:00:00'),
('B72树脂加固', '颜料加固', '丙烯酸树脂B72', 0.75, 20, 200, '2024-01-01 00:00:00'),
('激光清洗', '表面清洗', '激光设备', 0.90, 10, 500, '2024-01-01 00:00:00'),
('环境控制', '环境调控', '空调、除湿、通风系统', 0.88, 50, 5000, '2024-01-01 00:00:00'),
('微生物修复', '生物修复', '功能微生物菌剂', 0.72, 15, 350, '2024-01-01 00:00:00'),
('纳米二氧化钛光催化', '自清洁', '纳米TiO2涂层', 0.80, 10, 380, '2024-01-01 00:00:00'),
('碳纤维加固', '结构加固', '碳纤维布、环氧树脂', 0.92, 40, 800, '2024-01-01 00:00:00');

CREATE TABLE protection_resources (
    id SERIAL PRIMARY KEY,
    type VARCHAR(50),
    name VARCHAR(100),
    capacity INT,
    cost_per_day DOUBLE PRECISION,
    available BOOLEAN DEFAULT true,
    created_at TIMESTAMP
);

INSERT INTO protection_resources (type, name, capacity, cost_per_day, available, created_at) VALUES
('设备', '三维激光扫描仪', 1, 1500, true, '2024-01-01 00:00:00'),
('设备', '高光谱成像系统', 1, 2000, true, '2024-01-01 00:00:00'),
('设备', '激光清洗设备', 2, 800, true, '2024-01-01 00:00:00'),
('设备', '环境监测系统', 5, 200, true, '2024-01-01 00:00:00'),
('材料', '纳米石灰加固剂', 1000, 0.28, true, '2024-01-01 00:00:00'),
('材料', '有机硅防水剂', 500, 0.15, true, '2024-01-01 00:00:00'),
('材料', 'B72树脂', 200, 0.50, true, '2024-01-01 00:00:00');

CREATE TABLE restoration_teams (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100),
    specialization VARCHAR(100),
    size INT,
    skill_level DOUBLE PRECISION,
    cost_per_day DOUBLE PRECISION,
    current_site_id INT REFERENCES grotto_sites(id),
    available_from DATE,
    created_at TIMESTAMP
);

INSERT INTO restoration_teams (name, specialization, size, skill_level, cost_per_day, current_site_id, available_from, created_at) VALUES
('敦煌壁画修复一队', '壁画修复', 8, 0.92, 4000, NULL, '2024-06-14', '2024-01-01 00:00:00'),
('敦煌壁画修复二队', '壁画修复', 6, 0.88, 3500, NULL, '2024-06-20', '2024-01-01 00:00:00'),
('石刻保护专业队', '石刻加固', 10, 0.85, 5000, NULL, '2024-06-14', '2024-01-01 00:00:00'),
('彩绘修复小组', '彩绘修复', 5, 0.90, 4500, NULL, '2024-07-01', '2024-01-01 00:00:00'),
('环境控制技术队', '环境调控', 4, 0.82, 3000, NULL, '2024-06-14', '2024-01-01 00:00:00'),
('结构工程一队', '结构加固', 12, 0.88, 6000, NULL, '2024-06-25', '2024-01-01 00:00:00'),
('科学检测中心', '检测分析', 6, 0.95, 5500, NULL, '2024-06-14', '2024-01-01 00:00:00');

CREATE TABLE site_priorities (
    id SERIAL PRIMARY KEY,
    site_id INT REFERENCES grotto_sites(id),
    priority_score DOUBLE PRECISION,
    urgency_level VARCHAR(20),
    last_assessment_date TIMESTAMP,
    assessment_notes TEXT,
    created_at TIMESTAMP
);

INSERT INTO site_priorities (site_id, priority_score, urgency_level, last_assessment_date, assessment_notes, created_at) VALUES
(1, 0.95, '紧急', '2024-06-01 00:00:00', '部分洞窟壁画酥碱严重，需紧急加固', '2024-01-01 00:00:00'),
(2, 0.80, '高', '2024-06-01 00:00:00', '砂岩风化较快，需要定期加固', '2024-01-01 00:00:00'),
(3, 0.75, '高', '2024-06-01 00:00:00', '石灰岩溶蚀明显，奉先寺需重点保护', '2024-01-01 00:00:00'),
(4, 0.85, '紧急', '2024-06-01 00:00:00', '泥塑彩绘风化严重，需紧急处理', '2024-01-01 00:00:00'),
(5, 0.70, '中', '2024-06-01 00:00:00', '石刻保存相对较好，定期监测即可', '2024-01-01 00:00:00'),
(6, 0.65, '中', '2024-06-01 00:00:00', '石灰岩风化中等，需关注水害', '2024-01-01 00:00:00'),
(7, 0.60, '中', '2024-06-01 00:00:00', '砂岩风化较慢，常规保护', '2024-01-01 00:00:00'),
(8, 0.72, '高', '2024-06-01 00:00:00', '窟内渗水问题需要解决', '2024-01-01 00:00:00'),
(9, 0.88, '紧急', '2024-06-01 00:00:00', '壁画起甲严重，需要紧急修复', '2024-01-01 00:00:00'),
(10, 0.68, '中', '2024-06-01 00:00:00', '风化速率中等，需关注盐害', '2024-01-01 00:00:00');
