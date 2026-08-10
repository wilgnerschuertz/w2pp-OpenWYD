-- HT starts with 150 in each attribute as its class baseline. Those values are
-- not player-spent points, so restore the level-derived free point balance for
-- rows created before the starter policy initialized score_bonus.
UPDATE character
SET score_bonus = GREATEST(
    level * 5 - ((str - 150) + (int - 150) + (dex - 150) + (con - 150)),
    0
)
WHERE class = 3
  AND str >= 150
  AND int >= 150
  AND dex >= 150
  AND con >= 150;
