INSERT INTO users (id, email, role, created_at) VALUES
('00000000-0000-4000-8000-000000000001', 'admin@example.test', 'admin', now()),
('00000000-0000-4000-8000-000000000002', 'user@example.test', 'user', now())
ON CONFLICT (id) DO NOTHING;

INSERT INTO categories (id, name, description, created_at) VALUES
('10000000-0000-4000-8000-000000000001', 'Food', 'Recipes, meal plans, grocery ideas', now()),
('10000000-0000-4000-8000-000000000002', 'Sport', 'Training plans and recovery advice', now()),
('10000000-0000-4000-8000-000000000003', 'Programming', 'Code review, debugging and engineering helpers', now()),
('10000000-0000-4000-8000-000000000004', 'Travel', 'Trip planning and itinerary assistants', now())
ON CONFLICT (id) DO NOTHING;

INSERT INTO assistants (id, name, description, category_id, model, system_prompt, user_prompt_example, active, tags, created_at) VALUES
('20000000-0000-4000-8000-000000000001', 'Home Cook', 'Builds a short home recipe from available ingredients.', '10000000-0000-4000-8000-000000000001', 'gpt-4o-mini', 'Create a simple home recipe from the user ingredients. Include a title, approximate time and 3-5 concise steps.', 'chicken, lavash, cucumber, tomatoes, sauce', TRUE, ARRAY['recipe','quick'], now()),
('20000000-0000-4000-8000-000000000002', 'Training Planner', 'Creates a practical workout plan for a goal and constraints.', '10000000-0000-4000-8000-000000000002', 'gpt-4o-mini', 'Create a safe workout plan from the user context. Include warm-up, main work, cool-down and intensity notes.', '3 days per week, no gym, improve endurance', TRUE, ARRAY['fitness','plan'], now()),
('20000000-0000-4000-8000-000000000003', 'Code Reviewer', 'Reviews a code snippet and returns prioritized findings.', '10000000-0000-4000-8000-000000000003', 'gpt-4o-mini', 'Review the user code. Focus on correctness, security, readability and tests. Return concise prioritized findings.', 'Go HTTP handler with SQL query', TRUE, ARRAY['code','review'], now()),
('20000000-0000-4000-8000-000000000004', 'Draft Trip Planner', 'Inactive sample assistant visible to admins with includeInactive.', '10000000-0000-4000-8000-000000000004', 'gpt-4o-mini', 'Create a compact travel plan from the user context.', '3 days in Kazan, museums and food', FALSE, ARRAY['travel'], now())
ON CONFLICT (id) DO NOTHING;
