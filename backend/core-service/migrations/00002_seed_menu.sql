-- +goose Up
INSERT INTO categories (slug, name, sort_order) VALUES
    ('a-la-carte', 'A la carte', 1),
    ('desserts', 'Desserts', 2),
    ('drinks', 'Drink Menu', 3),
    ('brunch', 'Brunch Menu', 4),
    ('viva-la-noche', 'Viva La Noche', 5);

INSERT INTO dishes (category_id, name, description, price, sort_order)
SELECT c.id, d.name, d.description, d.price, d.sort_order
FROM (VALUES
    ('a-la-carte', 'Gazpacho Andaluz', 'Chilled heirloom tomato soup, cucumber, sherry vinegar, olive oil pearls', 6500, 1),
    ('a-la-carte', 'Jamón Ibérico de Bellota', '48-month cured acorn-fed ham, pan con tomate', 14500, 2),
    ('a-la-carte', 'Pulpo a la Gallega', 'Galician octopus, smoked paprika, potato espuma', 12000, 3),
    ('a-la-carte', 'Paella de Mariscos', 'Bomba rice, red prawns, mussels, saffron sofrito, for two', 28000, 4),
    ('a-la-carte', 'Cordero Lechal', 'Slow-roasted milk-fed lamb shoulder, rosemary jus', 24500, 5),
    ('a-la-carte', 'Lubina a la Sal', 'Salt-baked sea bass, citrus beurre blanc', 19500, 6),
    ('desserts', 'Churros con Chocolate', 'Cinnamon sugar churros, dark chocolate sauce', 5500, 1),
    ('desserts', 'Crema Catalana', 'Citrus-infused custard, caramelised sugar crust', 4800, 2),
    ('desserts', 'Tarta de Queso Vasca', 'Basque burnt cheesecake, Pedro Ximénez reduction', 5800, 3),
    ('desserts', 'Torrija', 'Caramelised brioche, vanilla ice cream', 5200, 4),
    ('drinks', 'Lunar Eclipse', 'Mezcal, blackberry, lime, activated charcoal', 7500, 1),
    ('drinks', 'Sangría Lúnico', 'Red wine, brandy, seasonal fruits', 6500, 2),
    ('drinks', 'Agua de Valencia', 'Cava, fresh orange juice, gin, vodka', 6800, 3),
    ('drinks', 'Horchata Fría', 'Tiger nut milk, cinnamon, lemon zest', 3500, 4),
    ('brunch', 'Huevos Rotos', 'Broken eggs, crispy potatoes, chistorra', 6800, 1),
    ('brunch', 'Tortilla Española', 'Classic potato and onion omelette, aioli', 5200, 2),
    ('brunch', 'Tostada de Aguacate y Gambas', 'Sourdough, avocado, garlic prawns, chilli', 6200, 3),
    ('viva-la-noche', 'Patatas Bravas', 'Crispy potatoes, spicy brava sauce, aioli', 3800, 1),
    ('viva-la-noche', 'Croquetas de Jamón', 'Creamy Ibérico ham croquettes', 4500, 2),
    ('viva-la-noche', 'Gambas al Ajillo', 'Sizzling prawns, garlic, guindilla pepper', 7200, 3),
    ('viva-la-noche', 'Pimientos de Padrón', 'Blistered Padrón peppers, flaky sea salt', 3600, 4)
) AS d (category_slug, name, description, price, sort_order)
JOIN categories c ON c.slug = d.category_slug;

-- +goose Down
DELETE FROM dishes
WHERE category_id IN (
    SELECT id FROM categories
    WHERE slug IN ('a-la-carte', 'desserts', 'drinks', 'brunch', 'viva-la-noche')
);
DELETE FROM categories
WHERE slug IN ('a-la-carte', 'desserts', 'drinks', 'brunch', 'viva-la-noche');
