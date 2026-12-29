from pathlib import Path

from qgis.core import (
    QgsCategorizedSymbolRenderer,
    QgsMarkerSymbol,
    QgsProperty,
    QgsRasterMarkerSymbolLayer,
    QgsRendererCategory,
    QgsSimpleMarkerSymbolLayer,
    QgsSingleSymbolRenderer,
    QgsSymbolLayer,
)
from qgis.PyQt.QtGui import QColor

# Le module se trouve dans <plugin>/services/ : les ressources sont dans
# <plugin>/resources/.
_PLUGIN_DIR = Path(__file__).resolve().parent.parent
_RESOURCES_DIR = _PLUGIN_DIR / "resources"

_CETACEAN_SYMBOLS = {
    "cachalot": "cachalot.png",
    "ziphius": "ziphius.png",
    "globicephale": "globicephale.png",
    "rorqual_bryde": "rorqual_bryde.png",
}

_CETACEAN_COLORS = {
    "cachalot": "#0072B2",
    "ziphius": "#CC79A7",
    "globicephale": "#E69F00",
    "rorqual_bryde": "#009E73",
}

CETACEAN_SIMPLE_MARKER_SCALE = 500_000.0
CETACEAN_SIMPLE_MARKER_SIZE_MM = 2.2
_CETACEAN_SYMBOL_MODE_KEY = "cetaceans_vs_ships/cetacean_symbol_mode"

_VESSEL_SYMBOLS = {
    "autre": "autre.png",
    "cargo": "cargo.png",
    "observation": "observation.png",
    "passager": "passager.png",
    "peche": "peche.png",
    "petit": "petit.png",
    "petrolier": "petrolier.png",
}

# Tailles en millimetres aux niveaux de zoom rapproches. Elles diminuent
# automatiquement lorsque le denominateur de l'echelle augmente.
CETACEAN_SYMBOL_SIZE_MM = 6
VESSEL_SYMBOL_SIZE_MM = 12
COLLISION_SYMBOL_SIZE_MM = 6

# Seuils d'echelle : plus le denominateur est grand, plus on est dezoome.
# Les tailles sont exprimees en millimetres sur l'ecran, pas en metres terrain.
_SYMBOL_SIZE_SCALE_EXPRESSION = """
CASE
    WHEN @map_scale >= 1000000 THEN 2
    WHEN @map_scale >= 500000 THEN 4
    WHEN @map_scale >= 200000 THEN 6
    ELSE {base_size}
END
"""


def _png_marker(image_path, size_mm, rotation_field=None, adaptive_size=True):
    """Construit un marqueur PNG avec taille adaptative et rotation optionnelle."""
    symbol = QgsMarkerSymbol()
    raster_layer = QgsRasterMarkerSymbolLayer(str(image_path), size_mm)
    if not symbol.changeSymbolLayer(0, raster_layer):
        raise RuntimeError(f"Impossible de créer le symbole PNG : {image_path}")

    # Réduction progressive des icônes lorsque la carte est dézoomée.
    if adaptive_size:
        raster_layer.setDataDefinedProperty(
            QgsSymbolLayer.PropertySize,
            QgsProperty.fromExpression(
                _SYMBOL_SIZE_SCALE_EXPRESSION.format(base_size=float(size_mm))
            ),
        )

    # Le champ rotation est exprimé en degrés. Le PNG doit être dessiné avec
    # son axe longitudinal orienté vers le haut pour une rotation directe.
    if rotation_field:
        raster_layer.setDataDefinedProperty(
            QgsSymbolLayer.PropertyAngle,
            QgsProperty.fromExpression(f'"{rotation_field}" + 90'),
        )

    return symbol


def _simple_marker(color_hex, size_mm):
    """Construit un point vectoriel simple coloré (sans coût raster)."""
    symbol = QgsMarkerSymbol()
    marker = QgsSimpleMarkerSymbolLayer()
    marker.setSize(float(size_mm))
    marker.setColor(QColor(color_hex))
    marker.setStrokeColor(QColor("#1F2933"))
    marker.setStrokeWidth(0.2)
    if not symbol.changeSymbolLayer(0, marker):
        raise RuntimeError("Impossible de créer le symbole simple")
    return symbol


def _configure_categorized_png_symbology(
    layer,
    field_name,
    symbol_directory,
    symbol_mapping,
    symbol_size_mm,
    rotation_field="rotation",
    adaptive_size=True,
):
    """Applique un renderer catégorisé et un symbole PNG par valeur."""
    if layer is None or not layer.isValid():
        raise ValueError("Couche QGIS absente ou invalide")

    field_index = layer.fields().indexFromName(field_name)
    if field_index < 0:
        raise ValueError(f"Champ '{field_name}' absent de la couche '{layer.name()}'")

    if rotation_field and layer.fields().indexFromName(rotation_field) < 0:
        rotation_field = None

    categories = []
    for category_value, filename in symbol_mapping.items():
        image_path = symbol_directory / filename
        if not image_path.is_file():
            raise FileNotFoundError(
                f"Symbole introuvable pour {category_value!r} : {image_path}"
            )

        symbol = _png_marker(
            image_path,
            symbol_size_mm,
            rotation_field=rotation_field,
            adaptive_size=adaptive_size,
        )
        categories.append(QgsRendererCategory(category_value, symbol, category_value))

    renderer = QgsCategorizedSymbolRenderer(field_name, categories)
    layer.setRenderer(renderer)
    layer.triggerRepaint()


def _configure_categorized_simple_symbology(
    layer,
    field_name,
    color_mapping,
    symbol_size_mm,
):
    """Applique un renderer catégorisé avec un point coloré par valeur."""
    if layer is None or not layer.isValid():
        raise ValueError("Couche QGIS absente ou invalide")

    field_index = layer.fields().indexFromName(field_name)
    if field_index < 0:
        raise ValueError(f"Champ '{field_name}' absent de la couche '{layer.name()}'")

    categories = [
        QgsRendererCategory(
            category_value,
            _simple_marker(color_hex, symbol_size_mm),
            category_value,
        )
        for category_value, color_hex in color_mapping.items()
    ]
    layer.setRenderer(QgsCategorizedSymbolRenderer(field_name, categories))
    layer.triggerRepaint()


def configure_cetacean_symbology(layer, map_scale=None):
    """Symbologie des cétacés, catégorisée par le champ ``species``."""
    mode = (
        "simple"
        if map_scale is None or float(map_scale) >= CETACEAN_SIMPLE_MARKER_SCALE
        else "png"
    )
    if (
        layer is not None
        and layer.isValid()
        and layer.customProperty(_CETACEAN_SYMBOL_MODE_KEY) == mode
        and isinstance(layer.renderer(), QgsCategorizedSymbolRenderer)
    ):
        return

    if mode == "simple":
        _configure_categorized_simple_symbology(
            layer=layer,
            field_name="species",
            color_mapping=_CETACEAN_COLORS,
            symbol_size_mm=CETACEAN_SIMPLE_MARKER_SIZE_MM,
        )
    else:
        # Sans rotation ni expression de taille : les icônes sont de profil
        # et restent à taille constante en vue rapprochée.
        _configure_categorized_png_symbology(
            layer=layer,
            field_name="species",
            symbol_directory=_RESOURCES_DIR / "symbol" / "cetaceans",
            symbol_mapping=_CETACEAN_SYMBOLS,
            symbol_size_mm=CETACEAN_SYMBOL_SIZE_MM,
            rotation_field=None,
            adaptive_size=False,
        )
    layer.setCustomProperty(_CETACEAN_SYMBOL_MODE_KEY, mode)


def update_cetacean_symbology_for_scale(layer, map_scale):
    """Adapte la symbologie des cétacés (points ou PNG) au niveau de zoom."""
    if layer is None:
        return
    try:
        if not layer.isValid():
            return
    except RuntimeError:
        return
    configure_cetacean_symbology(layer, map_scale=map_scale)


def configure_vessel_symbology(layer):
    """Symbologie des navires, catégorisée par le champ ``vessel_type``."""
    _configure_categorized_png_symbology(
        layer=layer,
        field_name="vessel_type",
        symbol_directory=_RESOURCES_DIR / "symbol" / "vessels",
        symbol_mapping=_VESSEL_SYMBOLS,
        symbol_size_mm=VESSEL_SYMBOL_SIZE_MM,
        rotation_field="rotation",
    )


def configure_collision_symbology(layer):
    """Symbologie unique des collisions, avec ``resources/icon.png``."""
    if layer is None or not layer.isValid():
        raise ValueError("Couche QGIS absente ou invalide")

    image_path = _RESOURCES_DIR / "icon.png"
    if not image_path.is_file():
        raise FileNotFoundError(f"Symbole des collisions introuvable : {image_path}")

    symbol = _png_marker(
        image_path,
        COLLISION_SYMBOL_SIZE_MM,
        rotation_field=None,
    )
    layer.setRenderer(QgsSingleSymbolRenderer(symbol))
    layer.triggerRepaint()
