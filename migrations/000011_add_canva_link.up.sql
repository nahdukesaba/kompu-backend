-- Canva design a publication is edited in; empty when there is none.
ALTER TABLE public.kompu_items ADD COLUMN canva_link TEXT NOT NULL DEFAULT '';
ALTER TABLE public.kompu_items
    ADD CONSTRAINT kompu_items_canva_link_kind CHECK (kind = 'publication' OR canva_link = '');
