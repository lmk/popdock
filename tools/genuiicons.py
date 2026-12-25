"""앱 아이콘(assets/app.ico)과 점프 목록 메뉴 아이콘(assets/menu/*.ico)을 그립니다. (Pillow 필요)"""
import os
from PIL import Image, ImageDraw

S = 1024
BLUE = (64, 156, 255, 255)  # 밝은 테마와 어두운 테마에서 모두 보이는 색
RED = (240, 90, 90, 255)
W = 92  # 선 굵기


def canvas():
    im = Image.new("RGBA", (S, S), (0, 0, 0, 0))
    return im, ImageDraw.Draw(im)


def line(d, pts, c=BLUE, w=W):
    d.line(pts, fill=c, width=w, joint="curve")
    for x, y in (pts[0], pts[-1]):
        d.ellipse((x - w / 2, y - w / 2, x + w / 2, y + w / 2), fill=c)


def add():
    im, d = canvas()
    d.rounded_rectangle((110, 110, 914, 914), 170, outline=BLUE, width=W)
    line(d, [(320, 512), (704, 512)])
    line(d, [(512, 320), (512, 704)])
    return im


def edit():
    im, d = canvas()
    d.polygon([(700, 110), (914, 324), (366, 872), (110, 914), (152, 658)], fill=BLUE)
    d.line([(588, 222), (802, 436)], fill=(0, 0, 0, 0), width=60)
    return im


def language():
    im, d = canvas()
    d.ellipse((90, 90, 934, 934), outline=BLUE, width=W)
    d.ellipse((320, 90, 704, 934), outline=BLUE, width=70)
    d.line([(110, 512), (914, 512)], fill=BLUE, width=70)
    return im


def autostart():
    im, d = canvas()
    d.arc((120, 160, 904, 944), -52, 232, fill=BLUE, width=W)
    line(d, [(512, 110), (512, 500)])
    return im


def about():
    im, d = canvas()
    d.ellipse((90, 90, 934, 934), outline=BLUE, width=W)
    d.ellipse((450, 270, 574, 394), fill=BLUE)
    line(d, [(512, 510), (512, 720)], w=104)
    return im


def quit_():
    im, d = canvas()
    d.ellipse((90, 90, 934, 934), outline=RED, width=W)
    line(d, [(362, 362), (662, 662)], RED)
    line(d, [(662, 362), (362, 662)], RED)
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
    for name, f in {"add": add, "edit": edit, "language": language, "autostart": autostart,
                    "about": about, "quit": quit_}.items():
        save(f(), f"assets/menu/{name}.ico", [48, 40, 32, 24, 20, 16])
    print("ok")
