"""앱 아이콘(assets/app.ico)과 점프 목록 메뉴 아이콘(assets/menu/settings.ico)을 그립니다. (Pillow 필요)"""
import math
import os
from PIL import Image, ImageDraw

S = 1024
BLUE = (64, 156, 255, 255)  # 밝은 테마와 어두운 테마에서 모두 보이는 색


def canvas():
    im = Image.new("RGBA", (S, S), (0, 0, 0, 0))
    return im, ImageDraw.Draw(im)


def settings():
    im, d = canvas()
    c = S / 2
    for k in range(8):  # 톱니
        a = math.radians(k * 45)
        d.line([(c, c), (c + 420 * math.cos(a), c + 420 * math.sin(a))], fill=BLUE, width=170)
    d.ellipse((c - 320, c - 320, c + 320, c + 320), fill=BLUE)
    d.ellipse((c - 150, c - 150, c + 150, c + 150), fill=(0, 0, 0, 0))
    return im


def app():
    """세로 메뉴가 작업표시줄 위로 열린 모습."""
    im, d = canvas()
    d.rounded_rectangle((60, 60, 964, 964), 200, fill=(38, 110, 220, 255))
    d.rounded_rectangle((270, 160, 754, 690), 70, fill=(250, 252, 255, 255))
    for y, c in ((225, (255, 184, 56, 255)), (377, (80, 200, 120, 255)), (529, (240, 90, 90, 255))):
        d.rounded_rectangle((330, y, 426, y + 96), 26, fill=c)
        d.rounded_rectangle((470, y + 26, 694, y + 70), 22, fill=(150, 165, 190, 255))
    d.rounded_rectangle((160, 770, 864, 860), 45, fill=(16, 48, 110, 255))
    d.rounded_rectangle((442, 785, 582, 845), 30, fill=(250, 252, 255, 255))
    return im


def save(im, path, sizes):
    frames = [im.resize((n, n), Image.LANCZOS) for n in sizes]
    frames[0].save(path, sizes=[(n, n) for n in sizes], append_images=frames[1:])


if __name__ == "__main__":
    os.makedirs("assets/menu", exist_ok=True)
    save(app(), "assets/app.ico", [256, 128, 64, 48, 32, 24, 20, 16])
    save(settings(), "assets/menu/settings.ico", [48, 40, 32, 24, 20, 16])
    print("ok")
