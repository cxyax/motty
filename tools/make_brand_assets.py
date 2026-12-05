"""从 OpenTerm 原始应用图标生成桌面图标、关于页、侧栏和锁屏品牌资源。"""

import base64
from io import BytesIO
from pathlib import Path

from PIL import Image, ImageDraw


ASSETS = Path(__file__).resolve().parents[1] / "assets"
BLUE = (29, 100, 244)
CYAN = (9, 173, 226)
NAVY = (22, 47, 77)


def extract_art(image, box, colors):
    """按原稿的印刷色去除近白底色，保留字形和图标边缘的透明度。"""
    region = image.crop(box)
    result = Image.new("RGBA", region.size)
    pixels = []
    for rgb in region.getdata():
        # 用原稿颜色与白底的混合程度还原反锯齿，避免深色界面出现白边。
        ink = tuple(255 - value for value in rgb)
        best_error, best = float("inf"), (0, 0, 0, 0)
        for source, target in colors:
            channel = tuple(255 - value for value in source)
            opacity = min(1, sum(i * c for i, c in zip(ink, channel)) / sum(c * c for c in channel))
            error = sum((i - opacity * c) ** 2 for i, c in zip(ink, channel))
            if error < best_error:
                best_error = error
                best = (*target, round(255 * opacity)) if opacity > 0.025 else (0, 0, 0, 0)
        pixels.append(best)
    result.putdata(pixels)
    return result.crop(result.getbbox())


def write_svg(name, image):
    """给已有 SVG 入口内嵌品牌图像，使它可脱离应用资源目录单独使用。"""
    data = BytesIO()
    # 应用原稿有纸白底纹；SVG 仅作交换格式，压缩色表以免重复嵌入整个原稿。
    if image.mode == "RGB":
        image = image.quantize(colors=48)
    image.save(data, format="PNG", optimize=True)
    encoded = base64.b64encode(data.getvalue()).decode("ascii")
    width, height = image.size
    (ASSETS / name).write_text(
        f'<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" '
        f'width="{width}" height="{height}" viewBox="0 0 {width} {height}" role="img" aria-label="OpenTerm">\n'
        f'  <image width="{width}" height="{height}" xlink:href="data:image/png;base64,{encoded}"/>\n'
        '</svg>\n', encoding="utf-8")


def write_app_icon(symbol):
    """将纯终端符号居中排在满幅画布上，由系统统一处理 Dock 和任务栏图标的边缘。"""
    # 保留与小尺寸预览相同的图形占比，使用原稿符号而非放大预览缩略图。
    size, height = 512, 392
    glyph = symbol.resize((round(height * symbol.width / symbol.height), height), Image.Resampling.LANCZOS)
    icon = Image.new("RGB", (size, size), "white")
    icon.paste(glyph, ((size - glyph.width) // 2, (size - glyph.height) // 2), glyph)
    icon.save(ASSETS / "icon-mark.png", optimize=True)


def main():
    """从唯一的品牌原稿排出水平字标，为小尺寸图标单独留下终端符号。"""
    original = Image.open(ASSETS / "icon.png").convert("RGB")
    symbol = extract_art(original, (140, 96, 376, 342), [(BLUE, BLUE), (CYAN, CYAN)])
    write_app_icon(symbol)
    write_svg("icon.svg", original)

    # 关于页和配色预览共用的小图标只显示终端符号。
    tile = Image.new("RGBA", (416, 416))
    ImageDraw.Draw(tile).rounded_rectangle((0, 0, 415, 415), radius=85, fill="white")
    glyph = symbol.resize((round(318 * symbol.width / symbol.height), 318), Image.Resampling.LANCZOS)
    tile.alpha_composite(glyph, ((416 - glyph.width) // 2, (416 - glyph.height) // 2))
    tile.resize((104, 104), Image.Resampling.LANCZOS).save(ASSETS / "icon-tile.png", optimize=True)

    # 使用原有字形，深色背景时提亮字标，同时保持两种主题相同的间距和占位。
    mark = symbol.resize((118, 124), Image.Resampling.LANCZOS)
    for mode, ink, accent in (("light", NAVY, BLUE), ("dark", (239, 244, 251), (107, 161, 255))):
        word = extract_art(original, (80, 348, 435, 435), [(NAVY, ink), (BLUE, accent)])
        word = word.resize((406, round(406 * word.height / word.width)), Image.Resampling.LANCZOS)
        lockup = Image.new("RGBA", (552, 144))
        lockup.alpha_composite(mark, (4, (144 - mark.height) // 2))
        lockup.alpha_composite(word, (142, (144 - word.height) // 2))
        lockup.save(ASSETS / f"lockup-{mode}.png", optimize=True)
        write_svg(f"logo-{mode}.svg", lockup)


if __name__ == "__main__":
    main()
