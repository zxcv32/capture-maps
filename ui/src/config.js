const runtime = window.CAPTURE_MAPS_CONFIG || {};

export const googleMapsApiKey = runtime.googleMapsApiKey ?? process.env.REACT_APP_GOOGLE_MAPS_API_KEY;
// An empty string means the API is on the same origin as the UI.
export const apiHost = runtime.apiHost ?? process.env.REACT_APP_API_HOST;
