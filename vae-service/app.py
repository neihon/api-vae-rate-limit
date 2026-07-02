# script for running vae
# /generate service

import argparse

import numpy as np
import torch
from flask import Flask, jsonify, request

from vae import VariationalAutoencoder

#NOTE: model config
opt = argparse.Namespace(
    n_strikes=15,
    n_expiries=7,
    expiry_buckets=[7, 14, 30, 60, 90, 180, 365],
    latent_dim=8,
    lambda_arbitrage=0.1,
)

CHECKPOINT_PATH = "checkpoints/cvae_best.pt"
TRAIN_MEAN_PATH = "checkpoints/train_mean.npy"
TRAIN_STD_PATH = "checkpoints/train_std.npy"

#NOTE: ceiling on max samples requested
MAX_N_SAMPLES = 16

app = Flask(__name__)

# model load
device = torch.device("cpu")

vae = VariationalAutoencoder(opt)
# vae.load_state_dict(torch.load(CHECKPOINT_PATH, map_location=device))
vae.load_state_dict(torch.load(CHECKPOINT_PATH, map_location=device, weights_only=True))
vae.to(device)
vae.eval()

# shape (1, 105)
train_mean = np.load(TRAIN_MEAN_PATH)
train_std = np.load(TRAIN_STD_PATH)


@app.route("/generate", methods=["POST"])
def generate():
    body = request.get_json(silent=True)
    if body is None:
        return jsonify({"error": "request body must be valid JSON"}), 400

    n_samples = body.get("n_samples")

    if not isinstance(n_samples, int) or n_samples <= 0:
        return jsonify({"error": "n_samples must be a positive int"}), 400
    if n_samples > MAX_N_SAMPLES:
        return jsonify({"error": f"n_samples must be <= {MAX_N_SAMPLES}"}), 400

    # draw z from prior
    z = torch.randn(n_samples, opt.latent_dim, device=device)

    # (n_samples, 105) -> (n_samples, 15, 7)
    with torch.no_grad():
        x_hat = vae.decoder(z)
        x_hat = x_hat.view(-1, opt.n_strikes, opt.n_expiries)

    flat = x_hat.cpu().numpy().reshape(-1, 105)
    denorm = (flat * train_std + train_mean).reshape(-1, opt.n_strikes, opt.n_expiries)

    return jsonify({"surfaces": denorm.tolist()}), 200


@app.route("/health", methods=["GET"])
def health():
    return jsonify({"status": "ok"}), 200


if __name__ == "__main__":
    # app.run(host="0.0.0.0", port=5000)
    app.run(host="0.0.0.0", port=5005)