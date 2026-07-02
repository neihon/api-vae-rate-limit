## Prerequisites

1. train vae model and save result (run all cells in ipynb)
2. put checkpoints/ in vae-service/
   - needs cvae_best.pt, train_mean.npy, train_std.npy

## Run

### Generate Surfaces

`curl -X POST http://localhost:8080/batches -H "Content-Type: application/json" -d '{"n_samples": 2}'`

### Get Generated Surface by ID

`curl http://localhost:8080/batches/1`

### Get Full List of Surfaces

`curl http://localhost:8080/batches`
