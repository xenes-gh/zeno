-- Раскладка канваса: помимо самих виджетов нужен счётчик z-index,
-- чтобы новый виджет оказывался поверх старых и после перезагрузки.

ALTER TABLE workspace_layouts
    ADD COLUMN z_index_seed integer NOT NULL DEFAULT 10;
