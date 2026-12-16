# parle Plan

## Ideas To Explore

Highest IE number used: 33

### Deferred

### Open

- IE33: Pass settings to the code under test instead of through the environment, so the tests now
  marked serial for `t.Setenv` can run in parallel.
  - This changes product code, so it needs its own AC.
