-- Campo de Treino: use somente Javali nos geradores de monstros (1609-1697).
-- NPCs de serviço e treinadores ficam fora desse intervalo e permanecem intactos.
UPDATE mob_spawn_generator
SET leader_template = 'Javali',
    follower_template = 'Javali',
    updated_at = now()
WHERE generator_id BETWEEN 1609 AND 1697;
