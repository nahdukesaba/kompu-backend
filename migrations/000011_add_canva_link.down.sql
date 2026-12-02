-- Drops every saved Canva link.
ALTER TABLE public.kompu_items DROP CONSTRAINT kompu_items_canva_link_kind;
ALTER TABLE public.kompu_items DROP COLUMN canva_link;
