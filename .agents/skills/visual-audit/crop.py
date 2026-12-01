"""裁图放大工具（视觉审查用）。

用法：
  python .audit/crop.py images/gallery/gallery-Button-light.png .audit/crops/btn.png 100 200 400 120 4

参数：src dst x y w h [scale]（scale 默认 4，最近邻放大，便于判断 1px 细节）
"""

import sys

from PIL import Image


def main() -> int:
    if len(sys.argv) < 7:
        print(__doc__)
        return 2
    src, dst = sys.argv[1], sys.argv[2]
    x, y, w, h = (int(v) for v in sys.argv[3:7])
    scale = int(sys.argv[7]) if len(sys.argv) > 7 else 4
    im = Image.open(src).convert("RGB")
    box = (max(0, x), max(0, y), min(im.width, x + w), min(im.height, y + h))
    if box[2] <= box[0] or box[3] <= box[1]:
        print("empty crop box", box)
        return 1
    crop = im.crop(box).resize(((box[2] - box[0]) * scale, (box[3] - box[1]) * scale), Image.NEAREST)
    crop.save(dst)
    print(dst, crop.size)
    return 0


if __name__ == "__main__":
    sys.exit(main())
