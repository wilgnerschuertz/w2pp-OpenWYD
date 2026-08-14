-- Ordinary Poeira de Lac is reserved for +6 onward. Accessories may also use
-- its +9→+10 rate before the handler's hardcoded +10→+11 special step.
-- This row is live-reloaded by the game_refine_rate trigger from migration 0085.
INSERT INTO game_refine_rate (anvil, level_index, success_rate)
VALUES ('PL', 10, 10)
ON CONFLICT (anvil, level_index) DO UPDATE
SET success_rate = EXCLUDED.success_rate,
    updated_at = now();
