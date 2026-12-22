import {GoogleMap, useLoadScript} from "@react-google-maps/api";
import React from "react";
import {googleMapsApiKey} from "../config";

const center = {lat: 30.316963, lng: 78.032560}
const containerStyle = {
  width: '100%',
  height: '100%'
};

export let specs = {
  lat: center.lat,
  lng: center.lng,
  zoom: 13,
  radius: 3,
  mapTypeId: "roadmap"
};

export function MapAp({
  setDisplayLat,
  setDisplayLng,
  setMapZoom,
  setMapTypeId,
  setFormZoom
}) {
  const {isLoaded} = useLoadScript({
    googleMapsApiKey,
  })
  if (!isLoaded) {
    return <div>Loading...</div>
  }
  return <Map setDisplayLat={setDisplayLat} setDisplayLng={setDisplayLng}
              setMapZoom={setMapZoom} setMapTypeId={setMapTypeId}
              setFormZoom={setFormZoom}/>;
}

function Map({
  setDisplayLat,
  setDisplayLng,
  setMapZoom,
  setMapTypeId,
  setFormZoom
}) {
  const [mapref, setMapRef] = React.useState(null);
  const handleOnLoad = map => {
    setMapRef(map);
  };

  const handleCenterChanged = () => {
    if (mapref) {
      const newCenter = mapref.getCenter();
      setDisplayLat(parseFloat(newCenter.lat().toFixed(6)));
      setDisplayLng(parseFloat(newCenter.lng().toFixed(6)));
    }
  };

  function handleOnZoomChanged() {
    if (mapref) {
      const zoom = mapref.getZoom();
      setMapZoom(zoom);
      setFormZoom(zoom);
    }
  }

  function handleOnMapTypeIdChanged() {
    if (mapref) {
      setMapTypeId(mapref.getMapTypeId());
    }
  }

  return (
      <GoogleMap zoom={specs.zoom} center={center}
                 mapContainerStyle={containerStyle} mapTypeId={specs.mapTypeId}
                 onLoad={handleOnLoad}
                 onCenterChanged={handleCenterChanged}
                 onZoomChanged={handleOnZoomChanged}
                 onMapTypeIdChanged={handleOnMapTypeIdChanged}
      ></GoogleMap>
  )
}
