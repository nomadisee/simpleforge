DROP FUNCTION IF EXISTS public.set_last_edited();
CREATE FUNCTION public.set_last_edited()
    RETURNS trigger AS $$
BEGIN
    NEW.last_edited = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;