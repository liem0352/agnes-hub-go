#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""从 glyph 源图生成项目全套图标（纯标准库，不依赖 Pillow）。

为什么要自己画背景：
    glyph 来自 Agnes 官方标识，直接用官方蓝色圆角方块会让人误以为是官方出品。
    这里改用项目自己的配色（深青 + 亮青），并在右下角加一个「三节点汇聚」的
    hub 标记，代表多账号聚合成池。保留 glyph 是为了让老用户认得出这个网关是干什么的。

源图：assets/source/glyph.png（1134×1134，黑底白 glyph，取自 Agnes 官网 biglogo.png）

用法：
    python tools/build_icons.py
"""
import math
import os
import struct
import zlib

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
SOURCE = os.path.join(ROOT, "assets", "source", "glyph.png")

SS = 4                      # 超采样倍率
BG = (15, 139, 141)         # #0F8B8D 深青主色
DISC = (10, 95, 97)         # #0A5F61 hub 底盘
NODE = (127, 227, 212)      # #7FE3D4 亮青节点
GLYPH = (255, 255, 255)
RADIUS_RATIO = 0.2174       # 圆角半径 / 边长
GLYPH_W_RATIO = 0.44        # glyph 占边长比例（比官方略小，给 hub 让位）
GLYPH_CX, GLYPH_CY = 0.45, 0.44
HUB_CX, HUB_CY = 0.79, 0.78
HUB_R = 0.19
NODE_ORBIT = 0.095
NODE_R = 0.036
LINK_W = 0.016


def load_png_rgba(path):
    d = open(path, "rb").read()
    assert d[:8] == b"\x89PNG\r\n\x1a\n"
    pos, idat = 8, b""
    w = h = ct = 0
    while pos < len(d):
        ln = struct.unpack(">I", d[pos:pos + 4])[0]
        tag, data = d[pos + 4:pos + 8], d[pos + 8:pos + 8 + ln]
        pos += 12 + ln
        if tag == b"IHDR":
            w, h, bd, ct, _, _, inter = struct.unpack(">IIBBBBB", data)
            assert bd == 8 and ct in (2, 6) and inter == 0, (bd, ct, inter)
        elif tag == b"IDAT":
            idat += data
        elif tag == b"IEND":
            break
    raw = zlib.decompress(idat)
    bpp = 3 if ct == 2 else 4
    stride = w * bpp
    out = bytearray(w * h * 4)
    prev = bytearray(stride)
    p = 0
    for y in range(h):
        f = raw[p]; p += 1
        line = bytearray(raw[p:p + stride]); p += stride
        if f == 1:
            for i in range(bpp, stride):
                line[i] = (line[i] + line[i - bpp]) & 0xFF
        elif f == 2:
            for i in range(stride):
                line[i] = (line[i] + prev[i]) & 0xFF
        elif f == 3:
            for i in range(stride):
                a = line[i - bpp] if i >= bpp else 0
                line[i] = (line[i] + ((a + prev[i]) >> 1)) & 0xFF
        elif f == 4:
            for i in range(stride):
                a = line[i - bpp] if i >= bpp else 0
                c = prev[i - bpp] if i >= bpp else 0
                b = prev[i]
                pa, pb, pc = abs(b - c), abs(a - c), abs(a + b - 2 * c)
                pr = a if (pa <= pb and pa <= pc) else (b if pb <= pc else c)
                line[i] = (line[i] + pr) & 0xFF
        elif f != 0:
            raise ValueError("filter %d" % f)
        o = y * w * 4
        for x in range(w):
            s = x * bpp
            out[o + x * 4] = line[s]
            out[o + x * 4 + 1] = line[s + 1]
            out[o + x * 4 + 2] = line[s + 2]
            out[o + x * 4 + 3] = line[s + 3] if bpp == 4 else 255
        prev = line
    return w, h, out


def glyph_bbox(w, h, buf):
    x0, y0, x1, y1 = w, h, -1, -1
    for y in range(h):
        o = y * w * 4
        for x in range(w):
            i = o + x * 4
            if min(buf[i], buf[i + 1], buf[i + 2]) > 8:
                if x < x0: x0 = x
                if x > x1: x1 = x
                if y < y0: y0 = y
                if y > y1: y1 = y
    return x0, y0, x1, y1


def sample_glyph(gw, gbuf, gbox, rw, rh, rx, ry, n):
    x0, y0, x1, y1 = gbox
    sw, sh = x1 - x0 + 1, y1 - y0 + 1
    out = bytearray(n * n)
    for ty in range(rh):
        sy0 = y0 + int(ty * sh / rh)
        sy1 = max(y0 + int((ty + 1) * sh / rh), sy0 + 1)
        for tx in range(rw):
            sx0 = x0 + int(tx * sw / rw)
            sx1 = max(x0 + int((tx + 1) * sw / rw), sx0 + 1)
            acc = cnt = 0
            for sy in range(sy0, sy1):
                o = sy * gw * 4
                for sx in range(sx0, sx1):
                    i = o + sx * 4
                    acc += min(gbuf[i], gbuf[i + 1], gbuf[i + 2])
                    cnt += 1
            out[(ry + ty) * n + rx + tx] = acc // cnt if cnt else 0
    return out


def rounded_cov(n, radius):
    cov = bytearray(n * n)
    lo, hi, r2 = radius, n - radius, radius * radius
    for y in range(n):
        cy = y + 0.5
        qy = lo if cy < lo else (hi if cy > hi else cy)
        dy2 = (cy - qy) ** 2
        row = y * n
        for x in range(n):
            cx = x + 0.5
            qx = lo if cx < lo else (hi if cx > hi else cx)
            cov[row + x] = 1 if (cx - qx) ** 2 + dy2 <= r2 else 0
    return cov


def hub_layers(n):
    """返回 (disc, links, nodes) 三张 n×n 覆盖图。"""
    cx, cy = HUB_CX * n, HUB_CY * n
    r = HUB_R * n
    disc = bytearray(n * n)
    links = bytearray(n * n)
    nodes = bytearray(n * n)

    x0, x1 = max(0, int(cx - r - 2)), min(n, int(cx + r + 3))
    y0, y1 = max(0, int(cy - r - 2)), min(n, int(cy + r + 3))
    r2 = r * r
    for y in range(y0, y1):
        dy = y + 0.5 - cy
        for x in range(x0, x1):
            dx = x + 0.5 - cx
            if dx * dx + dy * dy <= r2:
                disc[y * n + x] = 1

    angles = (-math.pi / 2, math.pi / 6, 5 * math.pi / 6)
    pts = [(cx + NODE_ORBIT * n * math.cos(a), cy + NODE_ORBIT * n * math.sin(a)) for a in angles]
    half = LINK_W * n / 2
    for ax, ay in pts:
        for bx, by in pts:
            if ax == bx and ay == by:
                continue
            vx, vy = bx - ax, by - ay
            length2 = vx * vx + vy * vy
            for y in range(y0, y1):
                for x in range(x0, x1):
                    px, py = x + 0.5 - ax, y + 0.5 - ay
                    t = max(0.0, min(1.0, (px * vx + py * vy) / length2))
                    dx, dy = px - t * vx, py - t * vy
                    if dx * dx + dy * dy <= half * half:
                        links[y * n + x] = 1
    nr2 = (NODE_R * n) ** 2
    for nx, ny in pts:
        for y in range(y0, y1):
            for x in range(x0, x1):
                dx, dy = x + 0.5 - nx, y + 0.5 - ny
                if dx * dx + dy * dy <= nr2:
                    nodes[y * n + x] = 1
    return disc, links, nodes


def render(size, gw, gbuf, gbox):
    n = size * SS
    base = rounded_cov(n, RADIUS_RATIO * n)
    disc, links, nodes = hub_layers(n)

    rw = max(1, int(round(GLYPH_W_RATIO * n)))
    sw, sh = gbox[2] - gbox[0] + 1, gbox[3] - gbox[1] + 1
    rh = max(1, int(round(rw * sh / sw)))
    rx = int(round(GLYPH_CX * n - rw / 2))
    ry = int(round(GLYPH_CY * n - rh / 2))
    ga = sample_glyph(gw, gbuf, gbox, rw, rh, rx, ry, n)

    out = bytearray(size * size * 4)
    tot = SS * SS
    for y in range(size):
        for x in range(size):
            sr = sg = sb = sa = 0
            for sy in range(SS):
                row = (y * SS + sy) * n
                for sx in range(SS):
                    i = row + x * SS + sx
                    if not base[i]:
                        continue
                    if nodes[i]:
                        col = NODE
                    elif links[i]:
                        col = NODE
                    elif disc[i]:
                        col = DISC
                    else:
                        col = BG
                    a = ga[i]
                    sr += col[0] + (255 - col[0]) * a // 255
                    sg += col[1] + (255 - col[1]) * a // 255
                    sb += col[2] + (255 - col[2]) * a // 255
                    sa += 255
            o = (y * size + x) * 4
            if sa == 0:
                continue
            covered = sa // 255
            out[o] = min(255, sr // covered)
            out[o + 1] = min(255, sg // covered)
            out[o + 2] = min(255, sb // covered)
            out[o + 3] = sa * 255 // tot // 255
    return out


def write_png(path, size, rgba):
    def chunk(tag, data):
        body = tag + data
        return struct.pack(">I", len(data)) + body + struct.pack(">I", zlib.crc32(body) & 0xFFFFFFFF)
    raw = bytearray()
    stride = size * 4
    for y in range(size):
        raw.append(0)
        raw += rgba[y * stride:(y + 1) * stride]
    ihdr = chunk(b"IHDR", struct.pack(">IIBBBBB", size, size, 8, 6, 0, 0, 0))
    with open(path, "wb") as f:
        f.write(b"\x89PNG\r\n\x1a\n" + ihdr + chunk(b"IDAT", zlib.compress(bytes(raw), 9)) + chunk(b"IEND", b""))


def ico_bmp(size, rgba):
    hdr = struct.pack("<IiiHHIIiiII", 40, size, size * 2, 1, 32, 0, 0, 0, 0, 0, 0)
    xor = bytearray()
    for y in range(size - 1, -1, -1):
        o = y * size * 4
        for x in range(size):
            i = o + x * 4
            xor += bytes((rgba[i + 2], rgba[i + 1], rgba[i], rgba[i + 3]))
    return hdr + bytes(xor) + bytes(((size + 31) // 32) * 4 * size)


def write_ico(path, images):
    blobs = []
    for size, rgba in images:
        if size >= 256:
            tmp = path + ".tmp.png"
            write_png(tmp, size, rgba)
            blobs.append(open(tmp, "rb").read())
            os.remove(tmp)
        else:
            blobs.append(ico_bmp(size, rgba))
    head = struct.pack("<HHH", 0, 1, len(images))
    offset = 6 + 16 * len(images)
    entries = b""
    for (size, _), blob in zip(images, blobs):
        entries += struct.pack("<BBBBHHII", 0 if size >= 256 else size,
                               0 if size >= 256 else size, 0, 0, 1, 32, len(blob), offset)
        offset += len(blob)
    with open(path, "wb") as f:
        f.write(head + entries + b"".join(blobs))


def main():
    gw, gh, gbuf = load_png_rgba(SOURCE)
    gbox = glyph_bbox(gw, gh, gbuf)
    print("glyph bbox", gbox)
    cache = {}
    for size in (16, 24, 32, 48, 64, 128, 256, 512):
        cache[size] = render(size, gw, gbuf, gbox)
        print("  rendered", size)
    write_png(os.path.join(ROOT, "assets", "ICON.PNG"), 64, cache[64])
    write_png(os.path.join(ROOT, "assets", "ICON_256.PNG"), 256, cache[256])
    write_png(os.path.join(ROOT, "assets", "logo.png"), 512, cache[512])
    write_png(os.path.join(ROOT, "internal", "web", "static", "logo.png"), 64, cache[64])
    write_ico(os.path.join(ROOT, "tray", "app.ico"),
              [(s, cache[s]) for s in (16, 24, 32, 48, 64, 128, 256)])
    print("done")


if __name__ == "__main__":
    main()
