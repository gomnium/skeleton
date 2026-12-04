-- Existing routes retain their IDs, URLs, navigation entries and grants.
DO $$
BEGIN
  IF to_regclass('public.gomnium_frontend_routes') IS NOT NULL THEN
    UPDATE public.gomnium_frontend_routes SET component = 'pages/About.vue'
      WHERE application = '_frontend' AND component = 'about';
  END IF;
END;
$$;
