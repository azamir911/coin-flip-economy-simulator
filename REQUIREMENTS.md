# Requirements: coin-flip economy simulation

## Feature

A player who lands on a marked board tile starts a coin-flip sequence of up to X flips. Each success adds a reward and allows another flip. The first failure ends the sequence with no penalty.

## Goal

Using player data and a feature configuration, simulate the mechanic and report how rewards are distributed across the population, including how many players exceed a points threshold.

## Inputs (CSV)

**Players**

- `user_id`: unique player identifier.
- `rolls_sink`: total rolls the player spent on the coin-flip tile.
- `avg_multiplier`: average roll multiplier. It is the number of rolls spent per interaction, and it multiplies the points earned.
- `about_to_churn`: optional boolean, default false.

**Configuration**

- `max_successes`: maximum successes in one sequence.
- `p_success_n`: success probability of flip n.
- `points_success_n`: points for success n, accumulated with the earlier successes of the same sequence.

## Mechanic

- Interactions per player = `rolls_sink / avg_multiplier`.
- Each interaction attempts up to `max_successes` flips and stops at the first failure.
- Points are cumulative up to the success depth reached.
- For players about to churn, success probabilities are multiplied by 1.3.

## Output (CSV)

- `total_roll_interactions`
- `success_0_count` … `success_N_count`
- `total_points`
- `players_above_threshold`

## Deliverables

- Code that reads the inputs, runs the simulation at scale and writes the output.
- A CLI to set the reward threshold and, optionally, the churn multiplier.
- A short README covering how to run it, the assumptions and the effect of churn.
- Optionally, small tests of the core rules.
