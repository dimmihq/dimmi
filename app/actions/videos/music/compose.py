"""Composes the music under videos, so dimmi owns every note of it.

    python3 compose.py            writes calm.mp3, bright.mp3, focus.mp3 and evening.mp3

Needs numpy and ffmpeg. Each track is a loop without a seam: notes that ring
past its end ring on at its start.
"""

import subprocess
from pathlib import Path

import numpy as np

RATE = 44100
rng = np.random.default_rng(7)


def hz(note):
    return 440 * 2 ** ((note - 69) / 12)


class Loop:
    def __init__(self, seconds):
        self.n = int(seconds * RATE)
        self.dry = np.zeros((self.n, 2))
        self.wet = np.zeros((self.n, 2))

    def add(self, at, sound, gain=1.0, pan=0.0, wet=0.3):
        where = (int(at * RATE) + np.arange(len(sound))) % self.n
        sides = np.stack([sound * np.cos((pan + 1) * np.pi / 4), sound * np.sin((pan + 1) * np.pi / 4)], 1) * gain
        np.add.at(self.dry, where, sides * (1 - wet * 0.5))
        np.add.at(self.wet, where, sides * wet)

    def mixed(self, room=2.6):
        t = np.arange(int(room * RATE)) / RATE
        tail = rng.normal(size=(len(t), 2)) * np.exp(-t * 3.2 / room * 2)[:, None] * np.minimum(t / 0.02, 1)[:, None]
        tail = lowpass(tail, 4200)
        tail /= np.sqrt((tail**2).sum(0))
        spectrum = np.fft.rfft(self.wet, axis=0) * np.fft.rfft(tail, self.n, axis=0)
        return self.dry + np.fft.irfft(spectrum, self.n, axis=0)


def lowpass(x, cut):
    f = np.fft.rfftfreq(len(x), 1 / RATE)
    shape = 1 / (1 + (f / cut) ** 4)
    return np.fft.irfft(np.fft.rfft(x, axis=0) * (shape[:, None] if x.ndim > 1 else shape), len(x), axis=0)


def pad(note, lasts, bright=6):
    t = np.arange(int((lasts + 2.2) * RATE)) / RATE
    out = np.zeros(len(t))
    for cents in (-6, 0, 5):
        f = hz(note) * 2 ** (cents / 1200)
        for k in range(1, 9):
            out += np.sin(2 * np.pi * f * k * t + rng.uniform(0, 6.28)) / k * np.exp(-k / bright * 1.6)
    return out * np.minimum(t / 1.6, 1) * np.minimum(np.maximum(lasts + 2.2 - t, 0) / 2.2, 1) * 0.1


def keys(note, lasts=2.8, hard=1.0):
    """An electric piano: a sine bent by another, softer as it rings."""
    t = np.arange(int(lasts * RATE)) / RATE
    f = hz(note)
    bend = 1.5 * hard * np.exp(-t * 4) * np.sin(2 * np.pi * f * t)
    bell = 0.22 * hard * np.exp(-t * 9) * np.sin(2 * np.pi * f * 4 * t)
    ring = np.exp(-t * (1.1 + note / 90)) * np.minimum(t / 0.004, 1) * np.minimum((lasts - t) / 0.2, 1)
    return (np.sin(2 * np.pi * f * t + bend) + bell) * ring * 0.4


def pluck(note, lasts=1.1):
    t = np.arange(int(lasts * RATE)) / RATE
    f = hz(note)
    out = sum(np.sin(2 * np.pi * f * k * t) / k**1.3 * np.exp(-t * (3.5 + 2.2 * k)) for k in range(1, 7))
    return out * np.minimum(t / 0.003, 1) * np.minimum((lasts - t) / 0.1, 1) * 0.35


def bass(note, lasts):
    t = np.arange(int(lasts * RATE)) / RATE
    f = hz(note)
    out = np.sin(2 * np.pi * f * t) + 0.28 * np.sin(4 * np.pi * f * t) * np.exp(-t * 3)
    return out * np.minimum(t / 0.012, 1) * np.minimum((lasts - t) / 0.08, 1) * np.exp(-t * 0.7) * 0.5


def kick():
    t = np.arange(int(0.32 * RATE)) / RATE
    return np.sin(2 * np.pi * (48 * t + 5.2 * (1 - np.exp(-t * 32)))) * np.exp(-t * 13) * 0.8


def shaker(soft=1.0):
    t = np.arange(int(0.09 * RATE)) / RATE
    x = rng.normal(size=len(t))
    return (x - lowpass(x, 6000)) * np.exp(-t * 55) * np.minimum(t / 0.008, 1) * 0.16 * soft


def rim():
    t = np.arange(int(0.12 * RATE)) / RATE
    x = rng.normal(size=len(t))
    return (np.sin(2 * np.pi * 420 * t) * 0.5 + (x - lowpass(x, 2500)) * 0.4) * np.exp(-t * 38) * 0.35


def calm():
    beat = 60 / 72
    song = Loop(beat * 4 * 16)
    chords = [(48, (64, 67, 71, 74)), (45, (60, 64, 67, 71)), (41, (60, 64, 65, 69)), (43, (59, 62, 67, 69))]
    line = [79, None, 76, None, 74, 76, None, 71, 72, None, 71, None, 67, None, None, None]
    for bar in range(16):
        root, notes = chords[bar % 4]
        at = bar * beat * 4
        song.add(at, bass(root - 12, beat * 3.8), 0.5, wet=0.05)
        for i, n in enumerate(notes):
            song.add(at, pad(n - 12, beat * 4), 0.55, (-0.6, -0.2, 0.2, 0.6)[i], 0.5)
        for i, n in enumerate((notes[0], notes[2], notes[1], notes[3])):
            song.add(at + i * beat + rng.uniform(0, 0.015), keys(n, hard=0.6), 0.34, (-0.4, 0.3, -0.1, 0.4)[i], 0.45)
        if bar % 8 >= 4:
            for i in range(4):
                n = line[(bar % 4) * 4 + i]
                if n:
                    song.add(at + i * beat, keys(n, 3.4, 0.5), 0.36, 0.15, 0.6)
    return song.mixed(3.2)


def bright():
    beat = 60 / 104
    song = Loop(beat * 4 * 20)
    chords = [(50, (66, 69, 74)), (47, (66, 71, 74)), (43, (67, 71, 74)), (45, (64, 69, 73))]
    run = [0, 1, 2, 1, 0, 2, 1, 2]
    for bar in range(20):
        root, notes = chords[bar % 4]
        at = bar * beat * 4
        for i in range(8):
            up = 12 if (i in (3, 6) and bar % 2) else 0
            song.add(at + i * beat / 2, pluck(notes[run[i]] + up), 0.55, (-0.45, 0.45)[i % 2], 0.35)
        for n in notes:
            song.add(at, pad(n - 12, beat * 4, 5), 0.3, 0, 0.4)
        for i in (0, 1.5, 2.5):
            song.add(at + i * beat, bass(root - 12, beat * 0.9), 0.7, wet=0.03)
        if bar % 20 >= 4:
            for i in range(4):
                song.add(at + i * beat, kick(), 0.5, wet=0.02)
                song.add(at + (i + 0.5) * beat, shaker(), 0.9, 0.25, 0.15)
            for i in (1, 3):
                song.add(at + i * beat, rim(), 0.4, -0.15, 0.3)
    return song.mixed(1.8)


def focus():
    beat = 60 / 90
    song = Loop(beat * 4 * 16)
    chords = [(45, (57, 60, 64, 67)), (45, (57, 60, 65, 69)), (43, (55, 59, 62, 67)), (41, (57, 60, 64, 65))]
    for bar in range(16):
        root, notes = chords[bar // 2 % 4]
        at = bar * beat * 4
        for i in range(16):
            n = notes[(i * 3 + bar) % 4] + 12 * (1 + (i % 5 == 3))
            song.add(at + i * beat / 4, pluck(n, 0.7), 0.24 + 0.1 * (i % 4 == 0), 0.6 * np.sin(i * 0.8), 0.4)
        if bar % 2 == 0:
            for n in notes:
                song.add(at, pad(n, beat * 8, 4), 0.42, rng.uniform(-0.5, 0.5), 0.5)
        song.add(at, bass(root - 12, beat * 1.8), 0.6, wet=0.04)
        song.add(at + beat * 2.5, bass(root - 12, beat * 1.2), 0.45, wet=0.04)
        if bar >= 4:
            song.add(at, kick(), 0.42, wet=0.02)
            song.add(at + beat * 2, kick(), 0.42, wet=0.02)
            for i in range(8):
                song.add(at + i * beat / 2, shaker(0.6), 0.6, -0.3, 0.2)
    return song.mixed(2.2)


def evening():
    beat = 60 / 80
    song = Loop(beat * 4 * 16)
    chords = [(41, (57, 60, 64, 67)), (40, (55, 59, 62, 66)), (38, (57, 60, 62, 65)), (43, (59, 62, 65, 69))]
    line = [72, 74, 76, None, 74, 71, None, 67, 69, None, 72, 74, 71, None, 67, None]
    swing = 0.09 * beat
    for bar in range(16):
        root, notes = chords[bar % 4]
        at = bar * beat * 4
        for hit in (0, 2.5):
            for i, n in enumerate(notes):
                song.add(at + hit * beat + i * 0.012, keys(n, 2.4, 0.9), 0.3, (-0.3, -0.1, 0.1, 0.3)[i], 0.35)
        for i in (0, 1.75, 2.5):
            song.add(at + i * beat, bass(root - 12 + (7 if i == 1.75 else 0), beat * 1.1), 0.75, wet=0.03)
        for i in (0, 2.5):
            song.add(at + i * beat, kick(), 0.6, wet=0.02)
        for i in (1, 3):
            song.add(at + i * beat, rim(), 0.6, 0.1, 0.35)
        for i in range(8):
            song.add(at + i * beat / 2 + swing * (i % 2), shaker(0.8), 0.7, 0.3, 0.1)
        if bar % 8 >= 4:
            for i in range(4):
                n = line[(bar % 4) * 4 + i]
                if n:
                    song.add(at + i * beat + swing, keys(n + 12, 1.8, 0.6), 0.26, -0.2, 0.55)
    x = song.mixed(1.8)
    return lowpass(x, 5200)


for name, make in {"calm": calm, "bright": bright, "focus": focus, "evening": evening}.items():
    x = make()
    x = np.tanh(x / np.abs(x).max() * 1.4)
    raw = (x / np.abs(x).max() * 0.8 * 32767).astype("<i2").tobytes()
    subprocess.run(
        ["ffmpeg", "-y", "-v", "error", "-f", "s16le", "-ar", str(RATE), "-ac", "2", "-i", "-", "-b:a", "96k",
         str(Path(__file__).parent / f"{name}.mp3")], input=raw, check=True)
    print(name, round(len(x) / RATE, 1), "s")
