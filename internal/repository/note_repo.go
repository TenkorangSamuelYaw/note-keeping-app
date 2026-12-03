package repository

import (
	"context"
	"errors"
	"time"

	"notes-api/internal/model"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type NoteRepository struct {
	collection *mongo.Collection
}

func NewNoteRepository(db *mongo.Database) *NoteRepository {
	return &NoteRepository {
		collection: db.Collection("notes"),
	}
}

func (r *NoteRepository) CreateNote(ctx context.Context, note *model.Note) error {
	note.CreatedAt = time.Now().UTC()
	note.UpdatedAt = time.Now().UTC()
	note.ID = bson.NewObjectID() // Generate a new ObjectID for the note
	_, err := r.collection.InsertOne(ctx, note)
	if err != nil {
		return err
	}

	return nil

}

func (r *NoteRepository) GetAllNotes(ctx context.Context) ([]model.Note, error) {
	cursor, err := r.collection.Find(ctx, bson.D{}) // Find all documents in the collection
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var notes []model.Note
	err = cursor.All(ctx, &notes) // Decode all documents into the notes slice
	if err != nil {
		return nil, err
	}
	return notes, nil
}

var ErrorNoteNotFound = errors.New("note not found")

func (r *NoteRepository) GetNoteByID(ctx context.Context, id string) (*model.Note, error) {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, err // Return an error if the ID is not a valid ObjectID
	}
	var note model.Note
	err = r.collection.FindOne(ctx, bson.M{"_id": oid}).Decode(&note) // Find the note by ID and decode it into the note variable
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, ErrorNoteNotFound // Return a custom error if the note is not found
		}
		return nil, err // Return any other error that occurred during the query
	}
	return &note, nil // Return the found note
}

func (r *NoteRepository) UpdateNote(ctx context.Context, note *model.Note) error {
	note.UpdatedAt = time.Now().UTC() // Update the UpdatedAt field to the current time
	_, err := r.collection.UpdateOne(ctx, bson.M{"_id": note.ID}, bson.M{"$set": note}) // Update the note in the collection by its ID
	if err != nil {
		return err // Return an error if the update operation fails
	}
	return nil
}

func (r *NoteRepository) DeleteNote(ctx context.Context, id string) error {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return err // Return an error if the ID is not a valid ObjectID
	}
	_, err = r.collection.DeleteOne(ctx, bson.M{"_id": oid}) // Delete the note from the collection by its ID
	if err != nil {
		return err // Return an error if the delete operation fails
	}
	return nil
}
