# How Rivers Move

## The Outer Bank

Water in a bend does not flow at the same speed everywhere. It is faster near the outer bank, and there it carries soil away. The inner bank gets the soil that the water can no longer hold.1 The bend grows a little every year, and it also moves down the valley.

A flood does most of this work. In a dry summer the bend may not move at all, while a single week of high water can take a whole field.

## The Shortcut

Two bends can come so close to each other that only a narrow strip of land is left between them. The next flood breaks through it. The river takes the **shorter way**, and the old bend becomes a lake.

- The new way is steeper, so the water is faster.
- The old bend fills with mud within a few years.
- Maps of the area are *out of date* after one night.

A program can show all of this with very little code. It keeps the river as a list of points and moves each of them by a small step, and the step is longer where the bend is sharper:

```
for point in river {
    let push = point.bend * speed
    point.move(push)
}
```

1 The soil is mostly sand and gravel.
