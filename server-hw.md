# Server Hardware

## Actual Selection

| Component   | Criteria                                  | Selection                                                              | Remarks                              |
|-------------|-------------------------------------------|------------------------------------------------------------------------|--------------------------------------|
| CPU         | Best single-core performance              | [AMD Ryzen 9 9950X3D](https://www.newegg.com/p/N82E16819113884)        |                                      |
| CPU cooler  | Sufficient for CPU                        | [MSI MAG Coreliquid A13 360](https://www.newegg.com/p/N82E16835846070) | Free in Newegg bundle                |
| Case        | 3u, radiator support                      | [RackChoice 3U 360mm radiator](https://a.co/d/eUH7jNu)                 |                                      |
| PSU         | SFX form factor                           | [CORSAIR SF750](https://a.co/d/8463p3u)                                | For selected case                    |
| Motherboard | AM5 socket, PCIe 5.0 M.2 slot             | [ASUS TUF Gaming B850M-Plus WiFi](https://a.co/d/gT4oqSV)              |                                      |
| RAM         | 64GB DDR5, 6000MT/s or higher             | [Corsair Vengeance 2x48GB](https://a.co/d/g8l2US9)                     | 6000MT/s unstable with 2 >48gb DIMMs |
| SSD         | M.2 PCIe 5.0, 2TB or larger               | [WD_BLACK 2TB SN8100 M.2 2280](https://a.co/d/2vYImYy)                 |                                      |
| Rack rails  | 1u, adjustable depth, 100+ lbs, 22" depth | [NavePoint 1U](https://a.co/d/2nfvoDg)                                 |                                      |

## Likely Selections

| Component   | Criteria                           | Selection                                                 |
|-------------|------------------------------------|-----------------------------------------------------------|
| CPU         | Best single-core performance       | [AMD Ryzen 9 9950X](https://a.co/d/bz1rb9t)               |
| CPU cooler  | Air cooling, 120mm or larger       | [Noctua NH-U12A](https://a.co/d/0dXsZXO)                  |
| Case        | 4u, ATX, good airflow              | [SilverStone RM41-506](https://a.co/d/91NgOgR)            |
| PSU         | 500W+, 80+ Gold or higher, modular | [Seasonic CORE V2 GX-650](https://a.co/d/5KWR039)         |
| Motherboard | AM5 socket, PCIe 5.0 M.2 slot      | [ASUS TUF Gaming B850M-Plus WiFi](https://a.co/d/gT4oqSV) |
| RAM         | 64GB DDR5, 6000MT/s or higher      | [Corsair Vengeance 2x48GB](https://a.co/d/g8l2US9)        |
| SSD         | M.2 PCIe 5.0, 2TB or larger        | [WD_BLACK 2TB SN8100 M.2 2280](https://a.co/d/2vYImYy)    |
| Rack rails  | 1u, adjustable depth, 100+ lbs     | [StarTech.com 1U](https://a.co/d/0UWTD8b)                 |

## Alternatives

| Component | Criteria                            | Selection                                              |
|-----------|-------------------------------------|--------------------------------------------------------|
| CPU       | More L3 cache                       | [AMD Ryzen 9 9950X3D](https://a.co/d/gnMVEZF)          |
| Case      | 3u, radiator support                | [RackChoice 3U 360mm radiator](https://a.co/d/eUH7jNu) |
| PSU       | SFX form factor (for RackChoice 3u) | [CORSAIR SF750](https://a.co/d/8463p3u)                |
| Case      | Cheaper                             | [Chenbro RM42300-F](https://a.co/d/8JzWu1i)            |
| Case      | Cheaper                             | [Chenbro RM41300-FS81](https://a.co/d/a9w4iio)         |

## Notes

The 9950X3D might be a better choice than the 9950X because it has way more L3 cache,
helping simulation performance.

Testimonials:

- https://www.reddit.com/r/ModdedMinecraft/comments/1jnngum/l3_cache_size_is_important_for_heavily_modded/
- https://www.reddit.com/r/feedthebeast/comments/15m4xc2/comment/jvg9ino/?utm_source=share&utm_medium=web3x&utm_name=web3xcss&utm_term=1&utm_content=share_button
- https://forum.level1techs.com/t/minecraft-servers-and-x3d/210103/16

My experience:

I ended up returning the 9950X in favor of the 9950X3D, which I believe was a
good call:

- The 9950X3D has half "speed cores" and half "cache cores".
- The 9950X has only "speed cores".

The 9950X3D is configurable in a modern Linux kernel to prioritize cache cores
or speed cores. I believe the 9950X3D was the right call, because prioritizing
cache cores improves Minecraft tick performance by ~20%.
